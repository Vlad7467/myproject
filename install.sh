#!/bin/bash
# DarkNexus v1.0 – Full Infrastructure Installer
# Run on fresh Ubuntu 22.04/24.04 with root

set -e

echo "[*] DarkNexus Installer"
echo "[*] Updating system..."
apt update && apt upgrade -y

echo "[*] Installing dependencies..."
apt install -y golang-go python3 python3-pip wireguard openvpn nginx tor i2pd \
               git curl build-essential libssl-dev

# Clone repo (in production you would copy local files)
if [ ! -d /opt/darknexus ]; then
    mkdir -p /opt/darknexus
    cp -r . /opt/darknexus
fi

cd /opt/darknexus

echo "[*] Building Go backend..."
cd backend
go mod tidy
go build -o /usr/local/bin/darknexus main.go

echo "[*] Installing Python modules..."
pip3 install -r /opt/darknexus/requirements.txt

echo "[*] Configuring Tor hidden service..."
mkdir -p /var/lib/tor/darknexus
cat > /etc/tor/torrc <<EOF
HiddenServiceDir /var/lib/tor/darknexus/
HiddenServicePort 80 127.0.0.1:8080
HiddenServicePort 443 127.0.0.1:8443
EOF
systemctl enable tor
systemctl restart tor

echo "[*] Setting up systemd service..."
cat > /etc/systemd/system/darknexus.service <<EOF
[Unit]
Description=DarkNexus Backend
After=network.target tor.service

[Service]
Type=simple
User=root
ExecStart=/usr/local/bin/darknexus
Restart=always
RestartSec=10

[Install]
WantedBy=multi-user.target
EOF

systemctl enable darknexus
systemctl start darknexus

echo "[+] Installation complete."
echo "    Panel URL: http://$(curl -s ifconfig.me):8080"
echo "    Tor .onion: $(cat /var/lib/tor/darknexus/hostname)"
echo "    API available at /api"
echo "    Client apps located in /opt/darknexus/clients"
