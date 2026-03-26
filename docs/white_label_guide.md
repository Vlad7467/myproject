# White‑Label Guide

1. Run `./scripts/white_label.sh` and enter your brand name.
2. The script will replace all occurrences of "DarkNexus" with your brand in:
   - Web panel HTML
   - README
   - Config files
3. Customize the logo by replacing `static/logo.png` with your own.
4. Change the default JWT secret in `config/settings.yaml`.
5. Optionally modify the client app names and icons in the respective projects.
6. Rebuild client binaries with your branding.
7. Distribute as your own product.
