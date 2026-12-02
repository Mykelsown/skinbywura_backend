# Going live on Nobus Cloud: step by step

This puts the whole shop on one Nobus virtual machine (Flexible Compute Service, "FCS"): the website,
the API, the database and nightly backups. You need no Render or Vercel account, and the owner
dashboard is set up with one command on the server. Allow about an hour, plus waiting for DNS.

The Render + Vercel route in `DEPLOY.md` still works. Pick one; do not run both against the same domain.

## 0. What you will end up with

One server running four Docker containers, all started from `deploy/nobus/docker-compose.yml`:

| Container | What it does |
| --- | --- |
| `web` | Caddy. Gets and renews the HTTPS certificate by itself, serves the React site, forwards `/api/...` to the API. |
| `api` | The Go API, built from this repo's `Dockerfile`. Creates and updates database tables on every start. |
| `db` | PostgreSQL 16. Never reachable from the internet. Data lives in a Docker volume that survives restarts and rebuilds. |
| `backup` | Dumps the database once a day and keeps the last 14 days. |

The site and API share one domain, so sign-in cookies work on every browser, including iPhones.

Cost: Nobus bills in naira by the month while the server is running, whether or not it is busy.
Check their pricing calculator for the size you pick (step 2). There is no free tier.

## 1. Before you start

- **A domain** (for example `skinbywura.com`) and the login for its DNS settings.
- **Resend** for email: follow step 1 of `DEPLOY.md` (verify the domain, create an API key).
- **Paystack** (optional): a test secret key now, the live key once the business is approved.
- **A Nobus account** with billing set up: nobus.io.
- **An SSH key** on your computer. If `ls ~/.ssh/id_ed25519.pub` shows nothing, create one with
  `ssh-keygen -t ed25519` and press Enter through the questions.

## 2. Create the server on Nobus

The Nobus console labels below may differ slightly from what you see; the choices are what matter.

1. Create a new FCS instance (virtual machine).
2. Image: a current **Ubuntu LTS** release (24.04 if offered).
3. Size: at least **2 vCPU and 2 GB RAM**. Building the site and API on the server needs the memory;
   1 GB tends to fail during `npm ci` or the Go build.
4. Disk: 30 GB or more.
5. Login: add your SSH public key (`cat ~/.ssh/id_ed25519.pub`). Avoid password logins.
6. Networking: give it a **public (floating) IP address**.
7. Firewall / security group: allow inbound **22** (SSH), **80** (HTTP) and **443** (HTTPS). Nothing else.
   If you can, limit 22 to your own IP address.

Write down the public IP address.

## 3. Point the domain at the server

At your DNS provider, add an **A record**: name `@` (the bare domain), value = the server's public IP.
Add a second A record for `www` if you want it, and remove any old A records for the same names.

Check it from your computer (it can take minutes to hours):

```
dig +short skinbywura.com
```

It must print the server's IP before you go on, or Caddy cannot get the HTTPS certificate.

## 4. Prepare the server

Connect (Ubuntu images usually use the user `ubuntu`; use what Nobus shows for your image):

```
ssh ubuntu@<server-ip>
```

Then, on the server:

```
sudo apt update && sudo apt -y upgrade
sudo apt -y install git unattended-upgrades
curl -fsSL https://get.docker.com | sudo sh
sudo usermod -aG docker $USER
exit
```

Connect again with `ssh` so the Docker permission applies, and check: `docker compose version`.

`unattended-upgrades` installs security updates automatically. Docker starts on boot, and the
containers are set to restart by themselves, so the shop comes back after a reboot.

## 5. Get the code

Both repos must sit side by side in the same folder:

```
mkdir -p ~/skinbywura && cd ~/skinbywura
git clone https://github.com/Mykelsown/skinbywura_backend.git
git clone https://github.com/Mykelsown/skinbywura_frontend.git
```

If the repos are private, GitHub asks for a username and a personal access token (not your password).
Create a fine-grained token with read access to the two repos only.

## 6. Fill in the settings

```
cd ~/skinbywura/skinbywura_backend/deploy/nobus
cp .env.example .env
openssl rand -hex 24      # copy this for POSTGRES_PASSWORD
nano .env
chmod 600 .env
```

Every value is explained in the file. The ones you must set:

| Key | Value |
| --- | --- |
| `SITE_DOMAIN` | `skinbywura.com` (no https, no slash) |
| `SITE_URL` | `https://skinbywura.com` |
| `ACME_EMAIL` | your email, for certificate warnings |
| `POSTGRES_PASSWORD` | the random value from `openssl rand -hex 24` |
| `RESEND_API_KEY`, `MAIL_FROM`, `STORE_EMAIL` | from step 1 |
| `PAYMENT_NOTE` and `VITE_PAYMENT_NOTE` | how customers pay, same wording in both |

Leave `HTTP_PORT=80` and `HTTPS_PORT=443`. The `VITE_` values are the contact details, social links
and legal text shown on the site; anything left empty is hidden.

Never commit `.env` or copy it anywhere public: it holds the database password and API keys.

## 7. Start the shop

```
cd ~/skinbywura/skinbywura_backend/deploy/nobus
docker compose up -d --build
docker compose ps
docker compose logs -f web api
```

The first build takes several minutes. Wait for `listening addr=:8080` from `api` and a line about
the certificate being obtained from `web`, then press Ctrl+C (the shop keeps running) and open
`https://skinbywura.com`.

If the certificate fails, the logs say why. Almost always it is DNS not pointing at the server yet,
or port 80/443 closed in the Nobus firewall. Fix it, then `docker compose restart web`.

## 8. Add products

On your computer, fill in `catalog.csv` (copy `catalog.example.csv`; rules are in step 3 of
`DEPLOY.md`), copy it to the server, then load it:

```
scp catalog.csv ubuntu@<server-ip>:~/skinbywura/skinbywura_backend/deploy/nobus/
# then on the server:
cd ~/skinbywura/skinbywura_backend/deploy/nobus
docker compose cp catalog.csv api:/tmp/catalog.csv
docker compose exec api /app/importproducts -file /tmp/catalog.csv
```

Product photos go in the frontend repo under `public/images/`. Commit and push them, then update the
server (step 11).

Do not load `db/seed.sql` here: it holds placeholder products for local testing only.

## 9. Give the owner dashboard access

The owner signs up on the live site first, then on the server:

```
cd ~/skinbywura/skinbywura_backend/deploy/nobus
docker compose exec api /app/makeadmin -email owner@example.com
```

Signing in as that account shows a "Shop dashboard" button on the profile page (or open `/admin`).
Add `-revoke` to remove access.

## 10. Final checks (do all of them)

1. Sign up with a real email. You land on your profile.
2. Add a product, check out with delivery details. You get a confirmation email and `STORE_EMAIL` gets an alert.
3. Profile shows the order as "Awaiting confirmation".
4. "Forgot password": the email arrives, the link opens the reset page, the new password works.
5. Send a message from the Contact page. It arrives at `STORE_EMAIL`.
6. Refresh a deep link such as `/products/1`. It loads.
7. Open `/admin` as the owner and mark the test order Confirmed. The customer gets an email.
8. `docker compose exec backup ls /backups` lists a backup file.

Card payment (optional): set `PAYSTACK_SECRET_KEY` in `.env`, run `docker compose up -d`, and in
Paystack set the webhook URL to `https://skinbywura.com/api/payments/paystack/webhook`. Then follow
steps 4 and 5 of section 4b in `DEPLOY.md` (test card, then live key).

## 11. Day-to-day running

**Update the shop after code changes** (both repos pushed to GitHub first):

```
cd ~/skinbywura/skinbywura_backend && git pull
cd ~/skinbywura/skinbywura_frontend && git pull
cd ~/skinbywura/skinbywura_backend/deploy/nobus && docker compose up -d --build
```

Database tables update themselves when the new API starts.

**After editing `.env`:** `docker compose up -d --build` (the rebuild is needed for `VITE_` values).

**Logs:** `docker compose logs --tail 100 api` (or `web`, `db`, `backup`).

**Orders and messages:** in the dashboard at `/admin`. For SQL:
`docker compose exec db psql -U skinbywura skinbywura`.

**Backups.** The `backup` container writes one compressed dump a day to a Docker volume on the same
server and keeps 14 days. That protects against mistakes, not against losing the server, so copy a
recent one off the server regularly, for example weekly:

```
# on the server
cd ~/skinbywura/skinbywura_backend/deploy/nobus
docker compose cp backup:/backups ./backups-copy
# on your computer
scp -r ubuntu@<server-ip>:~/skinbywura/skinbywura_backend/deploy/nobus/backups-copy ./skinbywura-backups
```

Nobus also offers object storage, which would let this happen automatically; that is not set up here.

**Restore a backup** (replaces everything in the database, so only do this on purpose):

```
cd ~/skinbywura/skinbywura_backend/deploy/nobus
docker compose stop api
docker compose exec db psql -U skinbywura -d postgres -c "DROP DATABASE skinbywura WITH (FORCE);" -c "CREATE DATABASE skinbywura OWNER skinbywura;"
docker compose cp ./backups-copy/<file>.sql.gz db:/tmp/restore.sql.gz
docker compose exec db sh -c "gunzip -c /tmp/restore.sql.gz | psql -U skinbywura skinbywura"
docker compose start api
```

## 12. Using a Nobus managed database instead (optional)

The bundled database is simplest. If you prefer Nobus to run the database:

1. Create a PostgreSQL database in the Nobus console and copy its connection string.
2. In `.env`: delete the `COMPOSE_PROFILES=bundled-db` line, uncomment `DATABASE_URL` and paste the
   string. Keep `?sslmode=require` if Nobus requires encrypted connections. Leave any value in
   `POSTGRES_PASSWORD` (Compose insists on one).
3. `docker compose up -d --build`. The `db` container no longer starts; the API and backups use the
   managed database.

## 13. What was and was not verified

Verified on a local machine with the same files: the four containers build and start, tables are
created, the site and API work over HTTPS through Caddy, deep links load, HTTP redirects to HTTPS,
the database port is not published, sign-in cookies are `Secure`, checkout, CSV import and
`makeadmin` work, the sign-in rate limit cannot be dodged with a fake `X-Forwarded-For` header,
the backup is written, data survives a restart, and the managed-database switch leaves `db` stopped.

Not verified: the Nobus console itself, a real Let's Encrypt certificate (locally Caddy used its own
certificate for `localhost`), and a Nobus managed database connection. Steps 2, 7 and 12 are where
to look if something differs.
