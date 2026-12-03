# HoneyTrap Learning Docs

A living reference for running, debugging, expanding, and understanding this project.

---

## Table of Contents

1. [Debugging — Follow the Request](#debugging)
2. [Server Commands Reference](#server-commands)
3. [Database Queries](#database-queries)
4. [Firewall](#firewall)
5. [Deploy Flow](#deploy-flow)
6. [Server Health](#server-health)
7. [Terminal-First Tools](#terminal-first-tools)
8. [Expanding the Honeypot](#expanding-the-honeypot)
9. [Making the Data Mean Something](#making-the-data-mean-something)
10. [Cool Tidbits](#cool-tidbits)

---

## Debugging

### The mental model

Always follow the request from outside in:

```
Browser/curl → DNS → UFW → nginx → api → postgres
```

Something in that chain is broken. Your job is to find where it stops.

---

### Step 1 — Is it a network problem?

```bash
dig smhnypt.xyz @8.8.8.8      # does the domain resolve?
curl -v http://138.68.233.176  # bypass DNS, test direct
ufw status                     # is the firewall blocking you?
```

| Result | Meaning |
|---|---|
| `dig` returns wrong IP | DNS not propagated yet — wait and retry |
| `curl` times out | UFW is blocking you, or nothing is listening |
| `curl` returns 502 | nginx is up but the API is down |
| `curl` returns 403 | nginx is up but the dist folder is empty |
| `curl` returns 200 but browser times out | DNS not propagated to your machine — flush cache |

Flush DNS on Mac:
```bash
sudo dscacheutil -flushcache && sudo killall -HUP mDNSResponder
```

---

### Step 2 — Are containers running?

```bash
docker compose ps
```

STATUS should be `Up` or `Up (healthy)`.
`Exited` or `Restarting` = that service is your culprit.

---

### Step 3 — Read the logs

```bash
docker compose logs api          # API logs
docker compose logs nginx        # nginx access + error logs
docker compose logs db           # postgres logs
docker compose logs honeypot     # honeypot logs
docker compose logs -f api       # follow in real time (Ctrl+C to stop)
```

Read from the **bottom up** — most recent error is at the bottom.

| Log message | Meaning |
|---|---|
| `connection refused` | that service isn't running |
| `column does not exist` | DB schema is out of date |
| `address already in use` | something else is on that port |
| `signal: killed` | out of memory — check `free -h` |
| `permission denied` | wrong user or file permissions |
| `no such file or directory` | a path is wrong in config or compose |

---

### Step 4 — Get inside the container

```bash
# Shell inside the API container
docker compose exec api sh

# Postgres shell
docker compose exec db psql -U honeypot_admin -d honeypot

# Check if nginx is actually serving your files
docker compose exec nginx ls /usr/share/nginx/html
```

---

### Step 5 — Check the host itself

```bash
ss -tlnp | grep 80    # is port 80 actually open on the host?
free -h               # out of memory?
df -h                 # disk full?
journalctl -n 50 --no-pager  # recent system events
```

Disk full and OOM are the two most common silent killers.
Container looks "running" but everything fails mysteriously — always check these.

---

### Real bugs we hit in this project

| Problem | How we found it | Fix |
|---|---|---|
| SSH stuck on port 22 | `ss -tlnp` showed port 22 | Ubuntu 24.04 uses `ssh.socket` — disabled it |
| Build killed silently | `signal: killed` in compose output | OOM — added swap, upgraded to $6 droplet |
| Site timing out in browser | `curl -v http://IP` worked fine | DNS not propagated — flushed Mac DNS cache |
| Nginx 403 | `docker compose logs nginx` said "directory index forbidden" | dist folder empty — ran rsync |
| API 500 on attempts | `docker compose logs api` said "column does not exist" | Old DB schema stuck in volume — `docker compose down -v` |
| OAuth 401 DNS error | `docker compose logs api` showed DNS lookup failure | api container on internal-only network — added `default` network in compose |

---

### The golden rule

**Read the error message.** Not around it — the actual words.
`column "country" does not exist` means the column doesn't exist.
`connection refused on port 5432` means postgres isn't running.
Most errors tell you exactly what's wrong. The reflex to Google before reading is worth fighting.

---

## Server Commands

### SSH in
```bash
ssh -p 4822 root@138.68.233.176
```

### Docker Compose
```bash
docker compose ps                    # container status
docker compose logs -f               # all logs, live
docker compose logs -f api           # one service, live
docker compose restart nginx         # restart one service
docker compose up -d                 # start everything detached
docker compose up -d --build         # rebuild and start (after code changes)
docker compose down                  # stop everything
docker compose down -v               # stop + wipe volumes (deletes DB data — careful)
```

### System
```bash
df -h                                # disk usage
free -h                              # memory
htop                                 # live resource monitor
swapon --show                        # check swap is active
apt-get update && apt-get upgrade -y # keep server patched
```

---

## Database Queries

```bash
# Open a postgres shell
docker compose exec db psql -U honeypot_admin -d honeypot
```

```sql
-- Latest 10 attempts
SELECT address, message, country, city, created_at
FROM attempts
ORDER BY created_at DESC
LIMIT 10;

-- Attack count by country
SELECT country, COUNT(*) AS hits
FROM attempts
GROUP BY country
ORDER BY hits DESC;

-- Most active attacker IPs
SELECT address, COUNT(*) AS hits
FROM attempts
GROUP BY address
ORDER BY hits DESC
LIMIT 20;

-- SSH client banners (fingerprint the tools being used)
SELECT message, COUNT(*) AS hits
FROM attempts
GROUP BY message
ORDER BY hits DESC;

-- Attacks in the last 24 hours
SELECT *
FROM attempts
WHERE created_at > NOW() - INTERVAL '24 hours'
ORDER BY created_at DESC;

-- Attacks per hour today
SELECT DATE_TRUNC('hour', created_at) AS hour, COUNT(*) AS hits
FROM attempts
WHERE created_at > NOW() - INTERVAL '24 hours'
GROUP BY hour
ORDER BY hour;

-- Quit psql
\q
```

---

## Firewall

```bash
ufw status

# Allow your IP from a new location (e.g. coffee shop, hotel)
ufw allow from YOUR_IP to any port 80 proto tcp comment 'temp access'

# Remove it when you're back home
ufw delete allow from YOUR_IP to any port 80 proto tcp

# Block an IP that's annoying you
ufw deny from THEIR_IP

# See rule numbers (needed for deleting specific rules)
ufw status numbered

# Delete rule by number
ufw delete 3
```

---

## Deploy Flow

```bash
# 1. Build frontend (only needed if you changed Vue code)
cd honeypot-frontend && npm run build && cd ..

# 2. Sync everything to the server
rsync -avz -e "ssh -p 4822" \
  --exclude '.git' \
  --exclude 'honeypot-frontend/node_modules' \
  ./ root@138.68.233.176:~/honeypot/

# 3. SSH in and rebuild containers
ssh -p 4822 root@138.68.233.176
cd honeypot && docker compose up -d --build
```

---

## Server Health

```bash
df -h          # disk usage — watch this, postgres grows over time
free -h        # memory
htop           # live CPU/RAM (install: apt-get install -y htop)
swapon --show  # confirm swap is active
```

Make swap survive reboots (run once):
```bash
echo '/swapfile none swap sw 0 0' >> /etc/fstab
```

---

## Terminal-First Tools

### On your Mac
```bash
# Manage DigitalOcean from the terminal — no dashboard needed
brew install doctl
doctl auth init
doctl compute droplet list
doctl compute droplet power-off <id>
doctl compute droplet resize <id> --size s-1vcpu-1gb

# Visual ping with graph
brew install gping
gping smhnypt.xyz

# Lazydocker — full TUI for Docker (highly recommend)
brew install lazydocker
lazydocker
```

### On the server
```bash
# Install lazydocker on the server too
curl https://raw.githubusercontent.com/jesseduffield/lazydocker/master/scripts/install_update_linux.sh | bash

# ncdu — visual disk usage explorer
apt-get install -y ncdu
ncdu /

# htop — better process monitor
apt-get install -y htop
```

### Shodan — see your server from the internet's perspective
```bash
# Install Shodan CLI (Mac)
pip3 install shodan

# Look up your server
shodan host 138.68.233.176
```
Create a free account at shodan.io first to get an API key.

---

## Expanding the Honeypot

### Upgrade to Cowrie (full fake Linux shell)

Cowrie is a production-grade SSH honeypot that lets attackers "log in" to a fake shell. It records every command they type, every file they try to download, every tool they run. Eye-opening.

What you get over the current setup:
- Attackers stay connected longer (they think they're in a real system)
- You see their full playbook — what they run after getting in
- Fake filesystem they can browse
- Session recordings you can replay

```bash
# Replace the current honeypot service with Cowrie
# In docker-compose.yml, swap the honeypot build for:
image: cowrie/cowrie:latest
```

Cowrie docs: https://cowrie.readthedocs.io

---

### Add more protocol listeners

Same pattern as the SSH honeypot — listen on a port, capture what connects, POST to your API.

| Port | Protocol | Why bots hit it |
|---|---|---|
| 23 | Telnet | IoT devices, ancient routers |
| 2375 | Docker API | Exposed Docker daemons = instant RCE |
| 3306 | MySQL | Looking for databases with no password |
| 6379 | Redis | Massively common misconfiguration |
| 5900 | VNC | Remote desktop access |
| 27017 | MongoDB | Same as Redis — often left open |

Each listener is ~50 lines of Go. Connect, read the first bytes the client sends, POST to your API, close.

---

## Making the Data Mean Something

### Contribute to threat intelligence feeds

**AbuseIPDB** — report every IP you catch. Defenders worldwide query this before allowing connections.
```bash
# Report an IP via their API
curl -d "ip=1.2.3.4&categories=18,22&comment=SSH scanner" \
  -H "Key: YOUR_API_KEY" \
  https://api.abuseipdb.com/api/v2/report
```

**DShield (SANS Internet Storm Center)** — submit your firewall/honeypot logs. They aggregate data from thousands of sensors globally and publish daily threat reports. You'd be part of that.
Sign up at: https://dshield.org/howto.html

---

### Build a public threat dashboard

Make `smhnypt.xyz` publicly readable (read-only, no auth needed for viewing). Automatically becomes something you can show anyone.

Add to the dashboard:
- **World map** of attack origins (Leaflet.js — free, open source)
- **Attack frequency chart** over time (Chart.js)
- **Top attacker IPs** leaderboard
- **SSH banner breakdown** — what tools are being used to attack

---

### Open source it

Push this project publicly and write a short blog post or README explaining what it does and what you've seen. The security community loves honeypot data. You'd get stars, contributors, and it goes straight on your resume as real work.

---

## Cool Tidbits

**Your server was found within minutes.** Automated scanners index the entire IPv4 space constantly. Shodan, Censys, and dozens of bot networks scan every IP every few hours. You were on lists before you even finished setting up.

**SSH banners fingerprint the attacker's tools:**
- `SSH-2.0-Go` → automated scanner, didn't bother to hide
- `SSH-2.0-libssh-0.9.3` → often Mirai botnet variants
- `SSH-2.0-PuTTY_Release_*` → usually a human
- `SSH-2.0-paramiko_*` → Python-based scanner

**Coordinated attacks are real.** You'll eventually see 50 IPs from the same /24 subnet hit you within minutes. That's a botnet being tasked. The IPs are compromised home routers and IoT devices — not the real attacker's machine.

**Honeypots have an evil twin problem.** Sophisticated attackers try to detect honeypots and bail. Common tells: responds too fast, too clean, no real filesystem state. Cowrie solves most of this by emulating a real system.

**The internet never sleeps.** Your attack graph will show traffic 24/7 from every timezone. There's no "off hours."

---

## E2E Tests

```bash
cd api
API_SECRET_KEY=your-key E2E_BASE_URL=http://138.68.233.176 go test -tags e2e -v ./e2e/...
```

## Seed Fake Data

```bash
./scripts/seed.sh 20 http://138.68.233.176
./scripts/seed.sh 50 http://138.68.233.176
```
