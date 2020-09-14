# An example basic image to use with rex
#
# NB the installing user is assumed to be "packer"
#
sleep 30
sudo apt-get update
sudo apt-get upgrade -y
sudo apt-get install -y python3-pip nginx python3-dev build-essential libssl-dev libffi-dev python3-setuptools python3-venv
# Make a parent directory for REX andf a virtual environment
mkdir ~/rex
cd ~/rex
python3 -m venv rexenv
source rexenv/bin/activate
# Install REX and Gunicorn in the virtual environment
pip install git+https://bitbucket.org/claughton/rex.git
pip install gunicorn
cat > wsgi.py << %EOF%
from rex.api import app
if __name__ == "__main__":
    app.run()
%EOF%
deactivate
sudo echo 'REXBINDIR=/home/packer/rex/bin' >> /etc/environment
# Create the systemd service for gunicorn
sudo cat > /etc/systemd/system/rex.service << %EOF%
[Unit]
Description=Gunicorn instance to serve rex
After=network.target

[Service]
User=packer
Group=www-data
WorkingDirectory=/home/packer/rex
Environment="PATH=/home/packer/rex/rexenv/bin:/home/packer/rex/bin"
ExecStart=/home/packer/rex/rexenv/bin/gunicorn --workers 3 --bind unix:rex.sock -m 007 wsgi:app

[Install]
WantedBy=multi-user.target
%EOF%
sudo systemctl start rex
sudo systemctl enable rex
# Configure Nginx
sudo cat > /etc/nginx/sites-available/rex << %EOF%
server {
    listen 80;
    server_name _;

    location / {
        include proxy_params;
        proxy_pass http://unix:/home/packer/rex/rex.sock;
    }
}
%EOF%
sudo ln -s /etc/nginx/sites-available/rex /etc/nginx/sites-enabled
sudo rm /etc/nginx/sites-enabled/default

# Install propka
sudo pip3 install propka
# Install reduce
sudo apt-get install -y make git g++
cd /opt
sudo git clone https://github.com/rlabduke/reduce.git
cd reduce
sudo make
sudo gzip reduce_wwPDB_het_dict.txt 
sudo make install
sudo mv /opt/reduce/reduce /usr/local/bin
# Make links to the publicly-visible REXBINDIR directory:
mkdir -p /home/packer/rex/bin
ln -s /usr/local/bin/reduce /home/packer/rex/bin
ln -s /usr/local/bin/propka3 /home/packer/rex/bin

