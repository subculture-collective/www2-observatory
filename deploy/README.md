# Deployment examples

These files are examples. Replace the placeholders before installing them.

- `observatory.Caddyfile`: a Caddy site for the dashboard behind a login. Import your own login
  snippet, and allow only your own account, with two-factor authentication.
- `www2-observatory-backup.service` and `.timer`: a daily online snapshot of the database and its
  key. Replace `CHECKOUT` with this folder's parent, and copy `scripts/backup.py` to
  `/usr/local/libexec/www2-observatory/`. Include the `backups` folder in your host's own backup.

After installing, check that the dashboard's public name asks for a login before it shows anything.
