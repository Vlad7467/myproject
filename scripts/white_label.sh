#!/bin/bash
read -p "Enter your brand name: " BRAND
sed -i "s/DarkNexus/$BRAND/g" /opt/darknexus/backend/panel/static/index.html
sed -i "s/DarkNexus/$BRAND/g" /opt/darknexus/README.md
sed -i "s/DarkNexus/$BRAND/g" /opt/darknexus/config/settings.yaml
echo "White label applied. Restart service: systemctl restart darknexus"
