# Pulse

**Website uptime + stock price watcher written in Go. Runs 24/7 for free on GitHub Actions and publishes a live status dashboard on GitHub Pages.**

🔗 **Live dashboard:** `https://sasmithatharushan.github.io/pulse/`

Pulse combines two of my earlier projects, websiteHealthChecker and stockmarketPriceScrapper, into one service built around a single `Watcher` interface.

## Features
- **Website monitoring:** Up / Slow / Down status, response time, 7, 30 and 90 day uptime, TLS certificate expiry
- **Stock / crypto prices:** price, daily % change and a price sparkline (Yahoo Finance, no API key needed; Finnhub optional)
- **A status page per site** with its recent incidents, linked from each card
- **Alerts on Discord or Telegram:** site down/up (after N consecutive failures), large daily price moves, certificates expiring soon
- **Weekly summary:** once a week, 7 day uptime for every site is sent to the same Discord or Telegram channel
- **Static dashboard** with light/dark mode, plus raw data at `/history.json`
- **Concurrent checks** with goroutines and per-check timeouts
- **Zero cost, no server:** GitHub Actions runs it every 15 minutes, history lives on a `data` branch, and Pages hosts the dashboard

- **Live search:** anyone can search a company ("tesla") or check any website from the dashboard, powered by a Go serverless API on Vercel

## How it works
Three free services, each doing what it's best at:
```
 ① Scheduled monitoring: GitHub Actions (cron */15)
  pulse run ──► Watchers (goroutines) ──► HTTPWatcher / StockWatcher
        ├── history.json   (stored on the `data` branch)
        ├── alerts ──► Discord / Telegram
        └── site/index.html ──► ② GitHub Pages (dashboard + search box)
                                        │  fetch (CORS)
                                        ▼
 ③ Live search API: Vercel Go functions (api/)
    /api/search?q=tesla      → matching tickers      (CDN-cached 1 h)
    /api/quote?symbol=TSLA   → price + 1-month chart (CDN-cached 60 s)
    /api/check?url=site.com  → up/down, latency, TLS (CDN-cached 30 s)
```

### Security & cost decisions
- **SSRF protection:** `/api/check` fetches URLs that strangers type in, which could be abused to reach internal networks or cloud metadata (`169.254.169.254`). The guard runs inside the dialer on the **resolved IP at connect time**, so DNS rebinding and redirects to private addresses are blocked too. Only ports 80/443/8080/8443 are allowed. See `lookup/site.go`.
- **CDN caching:** responses carry `s-maxage`, so Vercel's edge serves repeated lookups without calling Yahoo or the target site again.
- **Per-client rate limit:** 30 API requests a minute. It is held in memory, so on serverless hosting it applies per instance and is not a global quota.
- **CORS** only allows the dashboard's origin (configurable with `ALLOWED_ORIGINS`).
- **No HTML injection:** the search UI builds the page with `textContent` and never `innerHTML`.

Adding a new kind of monitor means implementing one interface:
```go
type Watcher interface {
    ID() string
    Kind() string
    Label() string
    Target() string
    Check(ctx context.Context) Result
    Alerts(s *Series) []string
}
```

## Deploy your own (free, about 5 minutes)
1. Create a **public** GitHub repo named `pulse` and push this code to `main`.
   (Public repos get unlimited free Actions minutes. A private repo would use up the free quota.)
2. **Settings → Pages → Build and deployment → Source: GitHub Actions.**
3. Edit `pulse.json` with your sites and tickers.
4. *(Optional)* add alert secrets under **Settings → Secrets and variables → Actions**:
   | Secret | What it is |
   |---|---|
   | `DISCORD_WEBHOOK_URL` | Discord channel → Edit → Integrations → Webhooks → New → Copy URL |
   | `TELEGRAM_BOT_TOKEN` + `TELEGRAM_CHAT_ID` | Create a bot with @BotFather and get your chat id from @userinfobot |
   | `FINNHUB_TOKEN` | Free key from finnhub.io, if Yahoo ever starts blocking requests |

   To check the connection, open **Actions → pulse → Run workflow**, tick **Send a test message** and run it.
5. **Actions → pulse → Run workflow.** Your dashboard will be at `https://<username>.github.io/pulse/`.
6. *(Live search)* Import the repo at [vercel.com/new](https://vercel.com/new) with Framework Preset **Other** and no build command. Put the resulting URL in `pulse.json` as `"apiBase"`, and set `ALLOWED_ORIGINS` in Vercel to your Pages origin if it differs from the default.

## Run locally
```bash
go run . check https://example.com   # one-off health check (exit 1 if down)
go run . run                         # check once, write site/index.html
go run . serve                       # dashboard + live search API at http://localhost:8080
go test ./...
```

## Configuration (`pulse.json`)
```json
{
  "title": "Pulse Status",
  "keep": 672,
  "sites":  [{ "name": "GitHub", "url": "https://github.com", "timeoutSeconds": 10, "failThreshold": 2 }],
  "stocks": [{ "symbol": "AAPL", "name": "Apple", "alertPercent": 3 }]
}
```
`keep` is the number of results stored per watcher (672 is 7 days at 15-minute checks). Any Yahoo symbol works, including `BTC-USD` and `^GSPC`.

## Free-tier notes
- GitHub may delay scheduled runs by a few minutes when it's busy, so checks are roughly every 15 minutes rather than exactly.
- GitHub pauses scheduled workflows in repos with no activity for 60 days. If that happens you'll get an email; re-enable it with one click in the Actions tab.
- Yahoo's chart endpoint is unofficial. If it starts failing, add a free `FINNHUB_TOKEN` secret and Pulse switches to Finnhub automatically.

## Tech
Go standard library only (no dependencies): `net/http`, `html/template`, `embed`, goroutines, `context`. Hosting: GitHub Actions + GitHub Pages + Vercel, all on free tiers.
