# An example basic image to use with rex
#
sleep 30
sudo apt-get update
sudo apt-get upgrade -y
sudo apt-get install -y python3-pip 
# Install REX
sudo pip3 install git+https://bitbucket.org/claughton/rex.git
