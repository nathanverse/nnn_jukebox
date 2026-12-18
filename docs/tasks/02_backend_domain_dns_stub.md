# Task 02 — Backend: Domain, DNS and stub HTTPS server

## Overview
Context: first step of the deploy plan in `docs/tasks/backlog/backend_deploy_raw.md` (sections 1 and 3). Before building CI/CD or the real backend, prove the path from DNS to a server we control. No CI/CD in this task: deploy by hand over SSH.

Description: buy the domain, point `api.<domain>` at a DigitalOcean Droplet, and run a tiny stub HTTP server behind Caddy (auto HTTPS). The stub echoes a response from one endpoint, so `curl https://api.<domain>/...` works from any machine.

## What to do
- [x] Buy the domain on Cloudflare Registrar (`nhomnhacnheo.fans`)
- [x] Create the smallest Droplet (Basic, 1 vCPU, 512 MB RAM, 10 GB disk); SSH access works
- [x] Add DNS `A` record `api.<domain>` → Droplet IP, "DNS only" (grey cloud)
- [x] Basic server hardening:
  - [x] Create non-root sudo user (`vu`), SSH keys only, disable password and root login
  - [x] Firewall: allow only 22, 80, 443 (UFW)
- [x] Write a stub server (Go, listening on `localhost:8080`):
  - [x] `GET /healthz` → `200 ok`
  - [x] `GET /echo?msg=hello` → responds with `hello` (or JSON `{"msg":"hello"}`)
- [x] Build the Linux binary, copy it to the Droplet by hand (`scp`), run it with a systemd service `jukebox.service`
- [x] Install Caddy; reverse proxy `api.<domain>` → `localhost:8080`
- Out of scope: CI/CD, Pages/frontend domain, Spotify redirect URI, secrets, SQLite, release layout, rollback

## Outcomes
- `dig +short api.<domain>` returns the Droplet IP
- `curl -i https://api.<domain>/healthz` returns `200` with a valid TLS certificate (no `-k`)
- `curl https://api.<domain>/echo?msg=hello` returns the echoed message
- Stub survives a reboot (systemd enabled) and Caddy serves HTTPS after reboot
- Only ports 22, 80, 443 reachable from outside; root and password SSH login disabled
