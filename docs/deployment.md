# DarkNexus Deployment Guide

## Prerequisites
- Ubuntu 22.04/24.04 server with root access
- Open ports: 80, 443, 51820 (WireGuard), 1194 (OpenVPN), 8443 (ShadowTLS)

## Installation
1. Upload repository to server.
2. Run `chmod +x install.sh && ./install.sh`.
3. After completion, note the .onion address.
4. Access panel via that onion address in Tor Browser.

## Configuration
- Edit `config/settings.yaml` to set your crypto wallet addresses.
- Add residential proxies to `config/proxies.txt` (one per line, format ip:port).
- Add forum URLs to `config/forums.txt` for the bot.

## Maintenance
- Run `./scripts/update.sh` to update binaries.
- Daily backups are saved via `./scripts/backup.sh` to IPFS.

## Security Notes
- All sensitive data is encrypted with AES‑256.
- Change default JWT secret.
- Use strong passwords for the panel admin.
