#!/bin/bash
BACKUP_DIR="/opt/backups"
TIMESTAMP=$(date +%Y%m%d_%H%M%S)
mkdir -p $BACKUP_DIR
tar -czf $BACKUP_DIR/darknexus_backup_$TIMESTAMP.tar.gz /opt/darknexus /etc/wireguard /etc/openvpn /var/lib/tor
# Optional: upload to IPFS
ipfs add $BACKUP_DIR/darknexus_backup_$TIMESTAMP.tar.gz
echo "Backup completed: $BACKUP_DIR/darknexus_backup_$TIMESTAMP.tar.gz"
