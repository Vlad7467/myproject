#!/bin/bash
cd /opt/darknexus
git pull origin main
cd backend
go build -o /usr/local/bin/darknexus main.go
pip3 install -r /opt/darknexus/requirements.txt --upgrade
systemctl restart darknexus
echo "Update completed"
