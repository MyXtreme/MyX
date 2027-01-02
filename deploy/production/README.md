# The production server

The backend runs on one Linux server, in Docker. The apps stay on Vercel, which passes `/v1` on to it:

```
browser → Vercel → Caddy → API, with its background jobs → PostgreSQL, Redis
        ╰────────→ Caddy → realtime, the live races ─────╯
```

A live race needs a WebSocket, which Vercel doesn't pass on, so for `/rt` browsers come to the server themselves. The API tells them the address (`REALTIME_URL` in `compose.yml`), together with the ticket that lets them in.

| File | What it does |
|---|---|
| `compose.yml` | the services |
| `caddy/Caddyfile` | HTTPS, and who may reach the API |
| `.env.example` | the settings. The real `.env` exists only on the server |
| `setup.sh` | prepares a new server |
| `deploy.sh` | puts a version live, and goes back to the one before when it doesn't start |
| `backup.sh`, `myx-backup.*` | the nightly backup |
| `restore.sh` | tests a backup, or puts it in place of the live database |

## Day to day

- **Deploy:** merge to `main`. Once CI has passed it builds the image and runs `deploy.sh` on the server. Requests wait the second or two the API needs to restart. Live races that are on end, and their players come back to the same room. A merge that changes nothing on the server restarts nothing.
- **When a deploy fails**, the version before keeps running, or comes back. The job's log in GitHub Actions says why. After a deploy that was cut off halfway, the next one can fail once while it tidies up: run it again.
- **Migrations** run before the new version starts and are not undone when going back, so each one has to leave the version before it working. `deploy.sh` saves a copy of the database first, as `~/backups/before-<commit>.dump`.

The rest is done on the server, as the user `deploy`, in `/opt/myx/deploy/production`:

```bash
docker compose ps                   # what is running
docker compose logs -f --tail 100 api realtime
./deploy.sh <full commit id>        # go back to an older version, or forward again
./restore.sh                        # test the newest backup; changes nothing live
docker compose pull && docker compose up -d   # new Postgres, Redis and Caddy patches: once a month
```

## Backups

`backup.sh` runs every night at 03:00 UTC. It copies the whole database to the bucket, keeps 30 days there and a week on the server, and then calls `BACKUP_PING_URL`. The monitor behind that address sends an email when a call is missing, so a backup that fails gets noticed even when the whole server is gone.

`./restore.sh` restores the newest backup next to the live database, prints the number of rows in each table of both, and drops the copy. Run it now and then: a backup that was never restored is only a hope. `./restore.sh --replace` makes the backup the live database, and keeps the old one under another name.

## Set up a server

1. **The server.** Ubuntu or Debian, with 1 GB of memory or more. Ports 22, 80 and 443 must be open to the internet.
   - On Oracle Cloud: image *Ubuntu 24.04*, shape *VM.Standard.A1.Flex* with 2 OCPUs and 12 GB, which is the whole free allowance. If it says "out of host capacity", try another availability domain or another day. Its network lets only port 22 in at first: add ingress rules for TCP 80 and 443.
2. **The address.** A domain that points to the server's IP address, such as a free subdomain from [DuckDNS](https://www.duckdns.org).
3. **The bucket.** A private one at any storage that speaks S3, and an access key for it. On Oracle that is *Object Storage* and a *Customer Secret Key*. Give the bucket a retention rule of 14 days: then not even someone who breaks into the server can delete the latest backups.
4. **Prepare it**, from a PC. The key pair is the one GitHub will deploy with:
   ```bash
   ssh-keygen -t ed25519 -N '' -C github-deploy -f deploy_key
   ssh ubuntu@SERVER "sudo DEPLOY_KEY='$(cat deploy_key.pub)' bash -s" <setup.sh
   ```
5. **Fill in `.env`** on the server. The file explains each setting.
6. **GitHub**, under *Settings → Secrets and variables → Actions*:
   - the secret `DEPLOY_KEY`: the contents of `deploy_key`, which can be deleted after that
   - the variable `DEPLOY_HOST_KEY`: what `ssh-keyscan -t ed25519 SERVER` prints
   - the variable `DEPLOY_HOST`: the server's address. From now on every merge deploys
   - after the first image: make the package `myx-core` public, so the server can download it
7. **Vercel.** Add `ORIGIN_SECRET` from `.env` as an environment variable, and replace the `rewrites` in `apps/myxtype/vercel.json` with:
   ```json
   "routes": [
     {
       "src": "/v1/(.*)",
       "dest": "https://API_DOMAIN/v1/$1",
       "transforms": [
         {
           "type": "request.headers",
           "op": "set",
           "target": { "key": "x-origin-secret" },
           "args": "$ORIGIN_SECRET",
           "env": ["ORIGIN_SECRET"]
         }
       ]
     }
   ]
   ```
8. **The monitor.** An outside service that opens `https://API_DOMAIN/readyz` every few minutes and waits for the nightly backup's call, with its address in `BACKUP_PING_URL`.
9. **Check it:** `sudo systemctl start myx-backup`, then `./restore.sh`.

## When the server is lost

Do steps 1, 4 and 5 again with a new server, point the domain to it, run `./deploy.sh <commit>` and then `./restore.sh --replace`. A new `.env` also has a new `ORIGIN_SECRET`, which goes to Vercel (step 7), and `DEPLOY_HOST` and `DEPLOY_HOST_KEY` change (step 6).
