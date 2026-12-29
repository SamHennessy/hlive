# hlivedocs

Documentation and demo site for [hlive](https://github.com/SamHennessy/hlive), built using hlive itself.

## Development

```
make run
```

Serves on `:3000` by default (override with `PORT`).

## Deployment

Deployed to `hlive.thefam.uk`, running as the `hlive-docs` systemd service on port 3002 behind a shared Caddy instance on an Oracle Cloud ARM VM (same host as the `blog` and `gymdj` projects).

- `make deploy` — cross-compiles a static Linux ARM64 binary, backs up the previous binary on the server, uploads the new binary + `deploy/assets`, installs/reloads the systemd unit, and restarts the service.
- `make revert` — restores the previous binary from the on-server backup and restarts the service.
- `make deploy-caddy` — uploads `deploy/Caddyfile.snippet` to the server; SSH in, append it to `/etc/caddy/Caddyfile`, then `sudo systemctl reload caddy`. This only needs to be done once (or when the snippet changes).
- `make logs` — tails the service's systemd journal.

### Observer

The [observer](https://hlive.thefam.uk/observer) for this site is at `/debug/hlive/`, behind a password. It can't change anything.

Make a password on your computer. Only its hash is written, to `deploy/observer.hash`, which Git ignores:

```
make password
```

To try it, run `make run` and open `http://localhost:3000/debug/hlive/`. To use it on the server, upload the hash, which restarts the site:

```
make deploy-password
```

The observer is off if there's no hash file. To turn it off on the server, delete the file in the deploy folder and restart. Use a long, random password, as a short one can be guessed from the hash.

A login lasts 12 hours, or until the server restarts. After 5 wrong passwords an address has to wait 15 minutes.

### One-time setup

1. Copy `.env.example` to `.env` and set `SERVER` (the SSH login) and `DEPLOY_DIR` (the folder on the server). Git ignores `.env`.
2. Point DNS: add an `A`/`AAAA` record for `hlive.thefam.uk` to the VM's IP.
3. Run `make deploy-caddy` and merge the snippet into the server's Caddyfile as described above. Caddy handles TLS automatically via Let's Encrypt.
4. Run `make deploy`.
