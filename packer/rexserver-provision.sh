# An example basic image to use with rex
#
# NB the installing user is assumed to be "packer"
#
sleep 30
sudo apt-get update
sudo apt-get upgrade -y
sudo apt-get install -y python3-pip nginx python3-dev build-essential libssl-dev libffi-dev python3-setuptools python3-venv redis
# Make a parent directory for REX andf a virtual environment
mkdir ~/rex
cd ~/rex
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
deactivate
# Create the systemd service for gunicorn
cat > rex.service << %EOF%
[Unit]
Description=Gunicorn instance to serve rex
After=network.target

[Service]
User=packer
Group=www-data
WorkingDirectory=/home/packer/rex
Environment="PATH=/home/packer/rex/rexenv/bin:/home/packer/rex/bin"
Environment="REXBINDIR=/home/packer/rex/bin"
ExecStart=/home/packer/rex/rexenv/bin/gunicorn --workers 3 --bind unix:rex.sock -m 007 wsgi:app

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
        proxy_pass http://unix:/home/packer/rex/rex.sock;
    }
}
%EOF%
sudo cp rex /etc/nginx/sites-available
sudo ln -s /etc/nginx/sites-available/rex /etc/nginx/sites-enabled
sudo rm /etc/nginx/sites-enabled/default
sudo systemctl restart nginx
#
# Install celery service files - uploaded by file provisioner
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
mkdir -p /home/packer/rex/bin
# Install propka
sudo pip3 install propka
sudo ln -s /usr/local/bin/propka3 /home/packer/rex/bin
# Install reduce
sudo apt-get install -y make git g++
cd /opt
sudo git clone https://github.com/rlabduke/reduce.git
cd reduce
sudo make
sudo gzip reduce_wwPDB_het_dict.txt 
sudo make install
sudo mv /opt/reduce/reduce /usr/local/bin
ln -s /usr/local/bin/reduce /home/packer/rex/bin
# Install fpocket
sudo apt install -y libnetcdf-dev
sudo git clone https://github.com/Discngine/fpocket.git
sudo make
sudo make install
sudo ln -s /usr/local/bin/dpocket /home/packer/rex/bin
sudo ln -s /usr/local/bin/fpocket /home/packer/rex/bin
sudo ln -s /usr/local/bin/mdpocket /home/packer/rex/bin
sudo ln -s /usr/local/bin/tpocket /home/packer/rex/bin
sudo ln -s /usr/bin/chmod /home/packer/rex/bin
sudo ln -s /usr/bin/mkdir /home/packer/rex/bin
# Install Autodock Vina and Autodock tools (Python3 port) for preparation
sudo apt install -y autodock-vina
sudo ln -s /usr/bin/vina /home/packer/rex/bin
sudo pip3 install git+https://github.com/jaimergp/autodocktools-prepare-py3k.git
sudo ls -s /usr/local/bin/prepare_receptor4.py /home/packer/rex/bin
sudo ls -s /usr/local/bin/prepare_ligand4.py /home/packer/rex/bin
