import flask
import subprocess
import base64
import os
import glob
import os.path as op
from flask import request, jsonify, abort, make_response, url_for
import tempfile
from distributed import Client

app = flask.Flask(__name__)
app.config["DEBUG"] = False

daskdir = os.environ.get("REXDASKDIR")
if not daskdir:
    raise RuntimeError("Error: REXDASKDIR environemnt variable not set")
scheduler_file = op.join(daskdir, "scheduler.json")
if not op.exists(scheduler_file):
    raise RuntimeError("Error: no dask scheduler appears to be running")
client = Client(scheduler_file=scheduler_file)

bindir = os.environ.get("REXBINDIR")
if bindir is None:
    raise OSError("Error: REXBINDIR environment variable not set")

ignorefile = op.join(bindir, ".rexignore")
if op.exists(ignorefile):
    with open(ignorefile) as f:
        ignored = f.read().split("\n")
else:
    ignored = []
ignored.append(".ignorefile")

applications = [
    op.basename(a)
    for a in glob.glob(op.join(bindir, "*"))
    if not op.basename(a) in ignored
]


@app.route("/", methods=["GET"])
def home():
    return "<h1>REX</h1><p>This site provides the API for the remote command execution service.</p>"


@app.errorhandler(404)
def not_found(error):
    return make_response(jsonify({"error": "Not found"}), 404)


@app.errorhandler(400)
def bad_request(error):
    return make_response(jsonify({"error": "Bad request"}), 400)


@app.errorhandler(401)
def bad_authentication(error):
    return make_response(jsonify({"error": "Authentication failed"}), 401)


@app.errorhandler(409)
def conflict(error):
    return make_response(jsonify({"error": "Bad status"}), 409)


@app.route("/api/v1/list", methods=["GET"])
def list_applications():
    return jsonify({"applications": applications}), 201


@app.route("/api/v1/execute", methods=["POST"])
def execute_command():
    """
    Synchronous execution of a command
    """
    if not request.json:
        abort(400)
    job = request.json
    if not "command" in job.keys():
        abort(400)
    command = job["command"].split()
    if not command[0] in applications:
        abort(404)
    else:
        command[0] = op.join(bindir, command[0])
    if not "secretkey" in job.keys():
        abort(401)
    if not job["secretkey"] == "SECRETKEY":
        abort(401)
    job["command"] = command
    result = runit(job)
    return jsonify({"result": result}), 201


def runit(job):
    """
    Run a command
    """
    with tempfile.TemporaryDirectory() as tmpdir:
        if "inputfiles" in job.keys():
            for filename in job["inputfiles"]:
                with open(op.join(tmpdir, filename), "wb") as f:
                    f.write(base64.b64decode(job["inputfiles"][filename]))

        result = subprocess.run(
            job["command"], cwd=tmpdir, stdout=subprocess.PIPE, stderr=subprocess.PIPE
        )
        r = result.__dict__
        r["stdout"] = r["stdout"].decode()
        r["stderr"] = r["stderr"].decode()

        filenames = glob.glob(tmpdir + "/*")
        outfiles = {}
        for filename in filenames:
            if op.isfile(filename):
                lfilename = op.relpath(filename, tmpdir)
                if not lfilename in job["inputfiles"]:
                    with open(filename, "rb") as f:
                        outdata = f.read()
                    outfiles[lfilename] = base64.b64encode(outdata).decode("ascii")
    r["outputfiles"] = outfiles
    return r


@app.route("/api/v2/submit", methods=["POST"])
def submit_command():
    """
    Submit a command for asynchronous execution
    """
    if not request.json:
        abort(400)
    job = request.json
    if not "command" in job.keys():
        abort(400)
    command = job["command"].split()
    if not command[0] in applications:
        abort(404)
    else:
        command[0] = op.join(bindir, command[0])
    if not "secretkey" in job.keys():
        abort(401)
    if not job["secretkey"] == "SECRETKEY":
        abort(401)
    job["command"] = command
    result = client.submit(runit, job)
    client.publsh_dataset(client.persist(result), name=result.key)
    return jsonify({"location": url_for("taskstatus", task_id=result.key)}), 202


@app.route("/api/v2/status/<task_id>")
def taskstatus(task_id):
    """
    Report task status, returning results if finished.
    """
    if not task_id in client.list_datasets():
        abort(404)
    task = client.get_dataset(task_id)
    if task.status == "pending":
        response = {
            "state": task.status,
            "status": "Pending...",
        }
    elif task.status != "failed":
        response = {
            "state": task.status,
        }
        if task.status == "completed":
            response["result"] = task.result()
            client.unpublish_dataset(task_id)
    else:
        response = {
            "state": task.status,
            "status": str(task.exception()),
        }
    return jsonify(response)


if __name__ == "__main__":
    app.run(host="0.0.0.0")
