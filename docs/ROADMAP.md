# HoneyTrap Roadmap

Ideas, improvements, and future work. Not a strict plan — just a living list.

---

## Recently Shipped

### CSV Export
"Export CSV" button in the dashboard header. Downloads all currently loaded attempts as a properly quoted CSV (`honeytrap-YYYY-MM-DD.csv`). Useful for pasting into an AI for manual analysis. Pure frontend — no backend changes.

---

## High Priority

### Proper database migrations (golang-migrate)
Currently postgres only runs init scripts on a fresh volume. Adding columns requires wiping all data.
Replace with golang-migrate so schema changes can be applied to live databases without data loss.
- https://github.com/golang-migrate/migrate

### Cowrie integration (full fake Linux shell)
Replace or supplement the current SSH honeypot with Cowrie.
Attackers get a fake shell — records every command they type, files they download, tools they run.
Far more valuable data than just the initial banner/credentials.
- https://cowrie.readthedocs.io

---

## Sensors

### More protocol listeners
Each is ~50 lines of Go using the existing listener pattern.

| Port | Protocol | Why |
|---|---|---|
| 23 | Telnet | ✅ Done |
| 2375 | Docker API | Exposed Docker = instant RCE, heavily scanned |
| 3306 | MySQL | Bots looking for passwordless databases |
| 6379 | Redis | Massively common misconfiguration |
| 5900 | VNC | Remote desktop |
| 27017 | MongoDB | Same as Redis |

### More server nodes
One sensor in one region sees limited traffic.
Add nodes in Frankfurt, Singapore, Tokyo to see region-specific attack patterns.
DigitalOcean makes this easy — same setup, different region.

---

## Data & Intelligence

### Contribute to threat intel feeds
- **AbuseIPDB** — report attacker IPs via their API, defenders worldwide query this
- **DShield (SANS)** — submit honeypot logs to the global sensor network

### Geographic attack map
Add a world map to the dashboard showing attack origins.
Leaflet.js — free, open source, easy to integrate.

### Attack frequency chart improvements
Current chart shows last 24 hours by hour.
Add: 7-day view, protocol breakdown, top countries over time.

### Protocol breakdown stat card
Add a stat card to the dashboard showing SSH vs Telnet vs other split.

---

## Infrastructure

### Proper deploy script
Update deploy.sh to handle the full flow:
- npm run build
- rsync
- git pull on server
- docker compose up --build

### SSH keepalive in config
Add to ~/.ssh/config on any machine used to manage the server:
```
Host 138.68.233.176
  Port 4822
  ServerAliveInterval 60
```

---

## Access Control / Multi-User (Deferred)

Three options discussed, decision pending:

**Option A: Second API key (viewer key)**
Add `VIEWER_API_KEY` to `.env`. Viewer key = GET only, admin key = full access. One hour of work. Downside: one shared key, can't revoke per person.

**Option B: Named invite tokens (recommended)**
`viewer_tokens` table: `(id, name, token, active)`. Generate a token per friend from an admin panel. Toggle `active=false` to revoke individually. Viewer tokens are read-only. ~3-4 hours across Go API + Vue frontend. Directly matches "a key I can turn on and off."

**Option C: Full OAuth + roles**
Google OAuth (creds already exist in fishing-ai project), `users` table with role column, session handling. Friends sign in with Google, admin approves. Weekend of work. Worth it if the dashboard becomes public-facing.

**Current leaning:** Option B when this gets prioritized.

---

## Longer Term

### Public threat dashboard
Make a read-only public view of smhnypt.xyz showing live attack data.
Becomes something shareable and impressive.

### Threat intel API
Expose an endpoint that returns recent attacker IPs.
Other people/tools can query it.
Stepping stone toward a GreyNoise-style data product.

### Open source the project
Clean up, write a good README, publish.
Security community actively shares and builds on honeypot tooling.
