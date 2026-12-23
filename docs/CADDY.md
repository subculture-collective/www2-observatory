# Caddy integration

The observatory does not need to be proxied through the public site. It only needs read access to the normal Caddy JSON access log.

Example Caddyfile fragment:

```caddyfile
www2.onnwee.me {
    log {
        output file /data/logs/www2/access.jsonl {
            mode 0640
            roll_size 50mb
            roll_keep 100
            roll_keep_for 720h
        }
        format json
    }

    reverse_proxy 127.0.0.1:8080
}
```

Set `CADDY_LOG_DIR` to the host directory behind `/data/logs/www2`, and mount only that directory read-only into the observatory container. The dedicated directory and the `OBS_ALLOWED_HOSTS=www2.onnwee.me` check prevent other virtual hosts from entering the database. Nothing about this changes the response sent to a visitor.

## Rotation

The tailer reads timestamped Caddy rotations oldest-first and the active file last. It supports gzip-compressed rotations, persists offsets by file identity, waits for partial lines to be completed, and suppresses duplicate records when a rotated file is recreated during compression.

The configuration above keeps raw logs for up to 30 days and 100 files of 50 MiB (about 5 GiB). Parsed records in Observatory's SQLite database are not automatically deleted.

## Dashboard exposure

`docker-compose.yml` publishes the dashboard only on `127.0.0.1:9099`. To reach it from elsewhere, put it behind a reverse proxy with a login, and allow only your own account, with two-factor authentication. Keep Observatory's own access log outside `/data/logs/www2`.

See [deploy/README.md](../deploy/README.md) for an example site.

Without a reverse proxy, use an SSH tunnel:

```sh
ssh -L 9099:127.0.0.1:9099 your-server
```

Then open `http://127.0.0.1:9099` locally.
