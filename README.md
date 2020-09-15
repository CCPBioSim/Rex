# REX

A simple remote execution web service

## Concept: 
install a collection of useful command-line driven tools on a certralised server, and then enable remote access to them in a way that makes them seem (almost) installed locally.

## Advantages: 
You only have to locally install a small simple web service client (works on Windows, Linux, Mac, etc.), to enable the use of any of the tools, and with API keys etc. you can control who has access to the tools.

## Disadvantages: 
The model is about moving data to the compute, rather than compute to the data (e.g. a containerization type solution), and there are some limitations on how the tools CLI works (no interactivity, all inputs explicitly defined)

## Implementation: 
Install your collection of useful tools on a `RexServer` (Flask/Gunicrn/Nginx webservice server). Install `rex` (Go executable, versions for all platforms) on your clients. For a tool on your `RexServer` that would be invoked there as:

    tool -i infile -o outfile

Run it locally as:

    rex tool -i infile -o outfile

`infile` gets sent from client to server, `tool` is run, then `outfile` is returned.

## Repository layout:

    /rex        the Flask server app
    /client     the Go client program `rex`
    /packer     templates to build RexServer images for AWS and Google Cloud
    /terraform  templates to launch RexServer instances

## Installation:

### Building a RexServer:
If you have access to AWS or Google Cloud, using [Packer](http://www.packer.io) and [Terraform](http://www.terraform.io) with the templates in /packer and /terraform could be a quick way to get going. Otherwise the script `rexserver-provision.sh` in the /packer directory should be a useful guide to hand-building on your own server.

Once your server is up, you can add whatever tools you like to it (subject to the limitations - see below), just by placing their executables in the $REXBINDIR directory.
**IMPORTANT**: This is currently a very alpha project and has no proper security features (SSL encryption, user authorization) - your only security is limiting end users knowledge of the ip address of your server, and making $REXBINDIR a place that only contains the tools you want to share (so not /usr/local/bin or similar).

### Obtaining and using the client (rex):
Download the version of rex for your platform from the /Downloads section of this repository. This can be done from the command line:

   wget -O rex https://bitbucket.org/claughton/rex/downloads/rex-<os>-<arch><ext>

where <os> is your operating system ("darwin", "linux", "windows", etc.), <arch> is your architecture ("amd64", "386", etc.) and <exe> is ".exe" for windows (otherwise nothing).

Once you have rex, point it at your `RexServer`:

    export REXSERVER=<ip address of server> # e.g. 34.67.12.567 or similar

And find out what tools are available to you:

    rex --list

Then start using them as you would if they were installed locally, just putting "rex" in front of the normal command.

## Limitations

`Rex` needs to know what input files need to be sent to the `RexServer`, so they must all be explicitly defined on the command line. Tools that take as inputs files that, within them, specify other input files that are required won't work. `Rex` also won't work woth tools that need interactivity, e.g. ask questions of the user as they run and need responses.

## Questions:

Please contact [Charlie Laughton](mailto:charles.laughton@nottingham.ac.uk)
