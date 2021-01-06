import flask
import json
import subprocess
import base64
import os
import glob
import os.path as op
from flask import request, jsonify, abort, make_response, url_for
import tempfile
from celery import Celery

app = flask.Flask(__name__)
app.config["DEBUG"] = False
#app.config['CELERY_BROKER_URL'] = 'redis://localhost:6379/0'
#app.config['CELERY_RESULT_BACKEND'] = 'redis://localhost:6379/0'

#celery = Celery(app.name, broker=app.config['CELERY_BROKER_URL'])
celery = Celery(app.name, broker='redis://localhost', backend='redis://localhost')
celery.conf.update(app.config)

bindir = os.environ.get('REXBINDIR')
if bindir is None:
    print('Error: REXBINDIR environment variable not set')
applications = [op.basename(a) for a in glob.glob(op.join(bindir,'*'))]

@app.route('/', methods=['GET'])
def home():
    return "<h1>REX</h1><p>This site provides the API for the remote command execution service.</p>"

@app.errorhandler(404)
def not_found(error):
    return make_response(jsonify({'error': 'Not found'}), 404)

@app.errorhandler(400)
def bad_request(error):
    return make_response(jsonify({'error': 'Bad request'}), 400)

@app.errorhandler(401)
def bad_authentication(error):
    return make_response(jsonify({'error': 'Authentication failed'}), 401)

@app.errorhandler(409)
def conflict(error):
    return make_response(jsonify({'error': 'Bad status'}), 409)

@app.route('/api/v1/list', methods=['GET'])
def list_applications():
    return jsonify({'applications': applications}), 201

@app.route('/api/v1/execute', methods=['POST'])
def execute_command():
    if not request.json:
        abort(400)
    job = request.json
    if not 'command' in job.keys():
        abort(400)
    command = job['command'].split()
    if not command[0] in applications:
        abort(404)
    else:
        command[0] = op.join(bindir, command[0])
    if not 'secretkey' in job.keys():
        abort(401)
    if not job['secretkey'] == 'SECRETKEY':
        abort(401)
    job['command'] = command
    result = runit(job)
    return jsonify(result), 201

def runit(job):
    with tempfile.TemporaryDirectory() as tmpdir:
        if 'inputfiles' in job.keys():
            for filename in job['inputfiles']:
                with open(op.join(tmpdir, filename), 'wb') as f:
                    f.write(base64.b64decode(job['inputfiles'][filename]))

        result = subprocess.run(job['command'],
                                cwd=tmpdir,
                                stdout=subprocess.PIPE,
                                stderr=subprocess.PIPE)
        r = result.__dict__
        r['stdout'] = r['stdout'].decode()
        r['stderr'] = r['stderr'].decode()
        
        filenames = glob.glob(tmpdir + '/*')
        outfiles = {}
        for filename in filenames:
            if op.isfile(filename):
                lfilename = op.relpath(filename, tmpdir)
                if not lfilename in job['inputfiles']:
                    with open(filename, 'rb') as f:
                        outdata = f.read()
                    outfiles[lfilename] = base64.b64encode(outdata).decode('ascii')
    return {'result': r, 'outputfiles': outfiles}

@celery.task(bind=True)
def long_task(self, job):
    #self.update_state(state='STARTED')
    result = runit(job)
    #self.update_state(state='SUCCESS')
    return result
    
@app.route('/api/v2/submit', methods=['POST'])
def submit_command():
    if not request.json:
        abort(400)
    job = request.json
    if not 'command' in job.keys():
        abort(400)
    command = job['command'].split()
    if not command[0] in applications:
        abort(404)
    else:
        command[0] = op.join(bindir, command[0])
    if not 'secretkey' in job.keys():
        abort(401)
    if not job['secretkey'] == 'SECRETKEY':
        abort(401)
    job['command'] = command
    task = long_task.apply_async(args=[job])
    return jsonify({'Location': url_for('taskstatus', task_id=task.id)}), 202

@app.route('/api/v2/retrieve', methods=['POST'])
def retrieve_command():
    if not request.json:
        abort(400)
    job = request.json
    if not 'jobdef' in job.keys():
        abort(400)
    if not 'secretkey' in job.keys():
        abort(401)
    if not job['secretkey'] == 'SECRETKEY':
        abort(401)
    jobdef = job['jobdef']
    jobid = jobdef['jobid']
    result = subprocess.run('tsp -c {}'.format(jobid),
                                stdout=subprocess.PIPE,
                                stderr=subprocess.PIPE)
    r = result.__dict__
    r['stdout'] = r['stdout'].decode()
    r['stderr'] = r['stderr'].decode()
    
    workdir = jobdef['workdir']
    filenames = glob.glob(tmpdir + '/*')
    outfiles = {}
    for filename in filenames:
        if op.isfile(filename):
            lfilename = op.relpath(filename, tmpdir)
            if not lfilename in jobdef['inputfiles']:
                with open(filename, 'rb') as f:
                    outdata = f.read()
                outfiles[lfilename] = base64.b64encode(outdata).decode('ascii')
    return jsonify({'result': r, 'outputfiles': outfiles}), 201
    
@app.route('/api/v2/status/<task_id>')
def taskstatus(task_id):
    task = long_task.AsyncResult(task_id)
    if task.state == 'PENDING':
        response = {
            'state': task.state,
            'status': 'Pending...',
        }
    elif task.state != 'FAILURE':
        response = {
            'state': task.state,
        }
        if task.ready():
            response['result'] = task.wait()
    else:
        response = {
            'state': task.state,
            'status': str(task.info),
        }
    return jsonify(response)
       
if __name__ == "__main__":
    app.run(host='0.0.0.0')
