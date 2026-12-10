# pinGo

> **It's not your Wi-Fi. pinGo proves it.**

pinGo is a tiny Go tool that watches your internet connection 24/7 and keeps a record of every drop, slowdown and outage. When your ISP says "it's probably your Wi-Fi," you show them the receipts.

> 🚧 **Work in progress.** pinGo is being built in the open. See the [roadmap](#roadmap) for what works today.

---

## Why

A speed test tells you how your internet is doing **right now**. But the real problems happen when you're not looking: the 3-minute outage at 2am, the slowdown every evening, the packet loss in the middle of a call.
 
pinGo runs quietly in the background and catches all of it. Then it tells you **whose fault it is**.

## How it works

Every few seconds, pinGo pings two places at the same time:
 
1. **Your router** (the box in your home)
2. **The internet** (`1.1.1.1` and `8.8.8.8`)
 
Comparing the two tells you where the problem is:
 
| Router | Internet | Verdict |
|--------|----------|---------|
| ✅ OK | ✅ OK | `OK` Everything's fine |
| ✅ OK | ❌ Down | `ISP` Your provider's fault |
| ❌ Down | ❌ Down | `LOCAL` Your Wi-Fi, router or device |
| ✅ OK | ⚠️ Slow or partial | `DEGRADED` Something's off |
 
If your router answers instantly but the internet doesn't, the problem is not in your home.

## Features

- Pings your router and the internet in parallel, every few seconds
- Classifies every moment as `OK`, `DEGRADED`, `LOCAL` or `ISP`
- Stores everything locally in SQLite *(planned)*
- DNS timing, Wi-Fi signal strength and periodic speed tests *(planned)*
- Local web dashboard with your connection's history *(planned)*
- One-click evidence report (graphs + outage list) to send to your ISP *(planned)*
- Single small binary, no dependencies to install

## Getting started
### Requirements

- [Go](https://go.dev/dl/) 1.22 or newer
- Windows (Linux and Android support planned)

### Build and run 

```sh
git clone https://github.com/alicmerjem/pingo.git
cd pingo
go build -o pingo.exe .
./pingo.exe
```

### Example output

```
21:45:05  router 3ms   1.1.1.1 18ms   8.8.8.8 21ms   OK
21:45:10  router 2ms   1.1.1.1 FAIL   8.8.8.8 FAIL   ISP
21:45:15  router 2ms   1.1.1.1 19ms   8.8.8.8 22ms   OK
```
 
Press `Ctrl+C` to stop. pinGo prints a summary before it exits.

### Options

| Flag | Default | Description |
|------|---------|-------------|
| `-interval` | `5s` | How often to ping |
| `-timeout` | `1s` | How long to wait before a ping counts as failed |
| `-threshold` | `100ms` | Latency above this counts as `DEGRADED` |

## Tips for the strongest evidence

- **Use a cable when it matters.** Plugging into the router with a LAN cable takes Wi-Fi out of the picture completely. If pinGo still sees `ISP` drops, there's nothing to argue about.
- **Log for a while.** A week of data showing a pattern beats one bad evening.
- **Pair it with an official test.** If your country's regulator has a measurement tool (in Bosnia and Herzegovina: RAK NetTest), run it during a bad stretch too. pinGo shows the pattern, the official test adds weight.

## Privacy 

Everything stays on your machine. pinGo only sends pings and, when enabled, speed tests. It never uploads your data anywhere.

## Roadmap 

- [ ] **Phase 1:** Live pinger with `OK` / `DEGRADED` / `LOCAL` / `ISP` classification
- [ ] **Phase 2:** SQLite storage and a heartbeat (so sleep or shutdown never looks like an outage)
- [ ] **Phase 3:** More probes: DNS, Wi-Fi signal, public IP, speed tests
- [ ] **Phase 4:** Outage detection with tests
- [ ] **Phase 5:** Web dashboard
- [ ] **Phase 6:** Evidence report (PDF)
- [ ] **Phase 7:** `pingo start / stop / status`, auto-start, pause
- [ ] **Later:** tray icon, Android or Raspberry Pi as an always-on probe

## License

All rights reserved. 