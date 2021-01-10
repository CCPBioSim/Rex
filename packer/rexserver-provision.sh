# An example basic image to use with rex
#
# NB the installing user is assumed to be "rex"
#
sleep 30
sudo apt-get update
sudo apt-get upgrade -y
sudo apt-get install -y python3-pip nginx python3-dev build-essential libssl-dev libffi-dev python3-setuptools python3-venv redis
# Make a virtual environment
cd 
python3 -m venv rexenv
source rexenv/bin/activate
# Install REX and Gunicorn in the virtual environment
pip install wheel 
pip install git+https://bitbucket.org/claughton/rex.git@devel
pip install gunicorn
pip install celery
pip install redis
cat > wsgi.py << %EOF%
from rex.api import app
if __name__ == "__main__":
    app.run()
%EOF%
# Create the systemd service for gunicorn
cat > rex.service << %EOF%
[Unit]
Description=Gunicorn instance to serve rex
After=network.target

[Service]
User=rex
Group=www-data
WorkingDirectory=/home/rex
Environment="PATH=/home/rex/rexenv/bin:/home/rex/bin"
Environment="REXBINDIR=/home/rex/bin"
ExecStart=/home/rex/rexenv/bin/gunicorn --workers 3 --bind unix:rex.sock -m 007 wsgi:app

[Install]
WantedBy=multi-user.target
%EOF%
sudo cp rex.service /etc/systemd/system
sudo systemctl start rex
sudo systemctl enable rex
# Configure Nginx
cat > rex << %EOF%
server {
    listen 80;
    server_name _;

    location / {
        include proxy_params;
        proxy_pass http://unix:/home/rex/rex.sock;
    }
}
%EOF%
sudo mv rex /etc/nginx/sites-available
sudo ln -s /etc/nginx/sites-available/rex /etc/nginx/sites-enabled
sudo rm /etc/nginx/sites-enabled/default
sudo systemctl restart nginx
#
# Install celery service files - previously uploaded by file provisioner
#
sudo cp /tmp/celery.conf /etc/tmpfiles.d
sudo cp /tmp/celery /etc/default/celery
sudo cp /tmp/celery.service /etc/systemd/system
sudo systemd-tmpfiles --create
sudo systemctl start celery
sudo systemctl enable celery
systemctl status celery.service

# Below add the commands to install whatever packages are desired.
# 
mkdir -p /home/rex/bin
# Install propka
pip install propka
ln -s /home/rex/.local/bin/propka3 /home/rex/bin
# Install reduce
sudo apt-get install -y make git g++
git clone https://github.com/rlabduke/reduce.git
cd reduce
make
gzip reduce_wwPDB_het_dict.txt 
sudo make install
sudo mv reduce /usr/local/bin
ln -s /usr/local/bin/reduce /home/rex/bin
# Install fpocket
cd
sudo apt install -y libnetcdf-dev
git clone https://github.com/Discngine/fpocket.git
cd fpocket
make
sudo make install
ln -s /usr/local/bin/dpocket /home/rex/bin
ln -s /usr/local/bin/fpocket /home/rex/bin
ln -s /usr/local/bin/mdpocket /home/rex/bin
ln -s /usr/local/bin/tpocket /home/rex/bin
ln -s /usr/bin/chmod /home/rex/bin
ln -s /usr/bin/mkdir /home/rex/bin
# Install Autodock Vina and Autodock tools (Python3 port) for preparation
sudo apt install -y autodock-vina
ln -s /usr/bin/vina /home/rex/bin
pip install git+https://github.com/jaimergp/autodocktools-prepare-py3k.git
pip install numpy
ln -s /home/rex/rexenv/bin/prepare_receptor4.py /home/rex/bin
ln -s /home/rex/rexenv/bin/prepare_ligand4.py /home/rex/bin
# Finally, deactivate the virtual environment
deactivate
