# 08 — Deployment (live demo on a VPS)

The professor can reach the app from his own terminal: `ssh -p 2222 shop.<domain>` (customer app), `ssh -p 2223 shop.<domain>` (admin app). The web parts sit behind the Traefik reverse proxy that already runs on the server.

## What goes where

| Part | Reached through | Why |
|---|---|---|
| SSH client app (2222), SSH admin app (2223) | the container's ports, published directly | SSH is not HTTP: it has no `Host` header and no TLS name, so Traefik cannot route it by hostname. The domain name alone (a DNS record) is what makes `ssh shop.<domain>` work |
| API (`API_HOST`) | Traefik, HTTPS, Let's Encrypt | The ordinary "website" part: `https://<API_HOST>/healthz` |
| Mailpit web interface (`MAIL_HOST`) | Traefik, HTTPS, **Mailpit login** | It lists every confirmation code, so it is protected by `MAILPIT_UI_AUTH` |
| PostgreSQL | nothing: internal network only | never published |

Files: `Dockerfile.prod` (builds one static `server` binary, runs as a non-root user), `compose.prod.yaml` (app, database, mailpit, Traefik labels), `.env.prod.example` (copy to `.env.prod`, which is gitignored), `.dockerignore` (keeps `.env*` out of the image).

## Setup on the server

1. **DNS.** Three records pointing at the server's IP: the SSH name (e.g. `shop.<domain>`), `API_HOST` (e.g. `api.shop.<domain>`), `MAIL_HOST` (e.g. `mail.shop.<domain>`).
2. **Firewall.** Open TCP 2222 and 2223 (in the provider's firewall and on the server). Docker publishes ports around `ufw`, so check with an outside connection, not with `ufw status`.
3. **Find the Traefik settings** (the existing proxy):
   ```sh
   docker ps --format '{{.Names}}\t{{.Image}}\t{{.Ports}}' | grep -i traefik
   docker inspect <traefik-container> --format '{{range $k,$v := .NetworkSettings.Networks}}{{$k}} {{end}}'   # its Docker network
   docker inspect <traefik-container> --format '{{json .Args}}'                                               # entry points, certresolver
   ```
   Put the network in `TRAEFIK_NETWORK`, the HTTPS entry point in `TRAEFIK_ENTRYPOINT` and the resolver name in `TRAEFIK_CERTRESOLVER`. Other apps' compose files on the server show the same three values in their labels.
4. **Copy the project** (the ZIP, or `git clone`), then `cp .env.prod.example .env.prod` and edit it: the hostnames, the passwords (`openssl rand -hex 24`), `DATABASE_URL` (same password as `POSTGRES_PASSWORD`), `MAILPIT_UI_AUTH`, `ADMIN_*`. If 2222 or 2223 is already used on the server, change `SSH_CLIENT_PORT` / `SSH_ADMIN_PORT`.
5. **Start:**
   ```sh
   docker compose -f compose.prod.yaml --env-file .env.prod up -d --build
   docker compose -f compose.prod.yaml --env-file .env.prod exec app server seed   # administrator + demo products
   ```
6. **Check** from another machine: `curl https://<API_HOST>/healthz` answers `200`, `ssh -p 2222 shop.<domain>` shows the welcome menu, `https://<MAIL_HOST>` asks for the Mailpit login.

Update after a change: `git pull` (or copy the new files), then the same `up -d --build`. The database, the mails and the SSH host key live in volumes, so they survive.

## Tested locally

The stack was built and run on a laptop in an isolated Compose project (no Traefik there): healthy, migrations applied, `seed` works, the admin app works over SSH, Mailpit answers 401 without the login and 200 with it, the database has no published port, the process runs as a non-root user, and the SSH host key stays the same after a restart. The Traefik labels were checked with `docker compose config`; routing and certificates can only be checked on the server.

## Things to know

- The admin app is reachable by anyone who can open the SSH port: its login screen is the only gate. Use a strong `ADMIN_PASSWORD`, and stop the stack after the demo (`docker compose -f compose.prod.yaml --env-file .env.prod down`; add `-v` only to wipe the data).
- Mailpit keeps every mail it receives; nothing leaves the server (it is a catch-all, as the teacher accepted: "Mailpit in dev and in prod, UI via a subdomain").
- The development stack (`compose.yaml`, `make ...`) is unchanged and independent.
