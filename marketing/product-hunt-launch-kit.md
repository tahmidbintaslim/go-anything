# go-anything launch kit

> Product Hunt launch kit: plan, social posts and marketing copy. Copied on Dec 15, 2026 from the working doc (https://claude.ai/artifact/UL1nHoQ44L8QS72V9bmmu1), which may be newer. Drafts only: nothing here has been posted.

Schedule verified Dec 16, 2026 · Product Hunt launch: Tuesday, Dec 22 at 3:01 PM Bangkok (8:01 AM UTC / 12:01 AM Pacific). The Product Hunt day ends Wednesday, Dec 23 at 2:59 PM Bangkok.

Nothing here has been posted or sent. Every post below is a draft for you to edit.

## Before launch

- **Holiday week:** Dec 22 is the week of Christmas, so US and European traffic is lighter. Personal messages and developer communities matter more than usual.
- **Hacker News:** go-anything is the best fit of your four products for a Show HN post. It's a developer tool with a clear claim and honest limits.
- **X handle:** none on the Product Hunt listing.

## Launch-day plan (Bangkok time)

### Monday, Dec 21

- LinkedIn teaser in the evening.
- List people who work on legacy apps, Go developers and people using Claude Code, Codex or Cursor.

### Tuesday, Dec 22

- **2:45 PM:** posts ready.
- **3:01 PM, live:** check the page, pinned comment and links.
- **3:05 PM:** LinkedIn, X, personal messages to Asia and Europe.
- **3 PM to 6 PM:** reply to comments.
- **8 PM to 9 PM (US East morning):** post Show HN and r/golang (optional), X follow-up, US messages. Stay online for the first hour of Show HN to answer questions.
- **11 PM to 12:30 AM:** reply to Product Hunt and HN comments.

### Wednesday, Dec 23

- **7 AM to 9 AM:** catch up on comments.
- **After 2:59 PM:** Post the go-anything thank-you when its Product Hunt day closes. UML Studio already launched on Sunday, Dec 20, so there is no Wednesday handoff.

## Social posts

### LinkedIn teaser (Monday evening)

Rewrites usually die in the same place: the "is the new one actually the same?" phase.

On Tuesday, Dec 22, I'm launching go-anything on Product Hunt. It records your app's real traffic and lets you port it to Go one route at a time, and a route only counts as done when it answers exactly like the original.

I'll share the link when it goes live at 3:01 PM Bangkok time.

\#golang #legacycode #opensource

### LinkedIn launch post (Tuesday, 3:05 PM)

go-anything is live on Product Hunt today.

It turns a risky rewrite into many small steps, each ending in a pass or fail check: • record saves your app's real requests and responses, with secrets redacted • init puts a Go front door in front of it, so ported routes run in Go and everything else still goes to the old app • verify replays the recording and fails on any difference, naming the field that changed

That loop suits coding agents well. Claude Code, Codex or Cursor port a route, run verify, and only move on when it passes.

On the example Express app, the Go port served about 57k requests per second against about 7k for one Node process. That app keeps data in memory, so a database-bound app will see less.

One static binary, no telemetry, free and MIT. Which stack would you port first? \[Product Hunt link\]

\#golang #ai #opensource #producthunt

### X thread (Tuesday, 3:05 PM)

1. go-anything is live on Product Hunt: port your legacy web app to Go, one verified route at a time. \[Product Hunt link\] (attach the GIF)
2. record: a local proxy saves real requests and responses, with passwords, tokens and cookies redacted.
3. init: a Go front door. Ported routes run in Go, everything else is proxied to the old app, so it can ship on day one.
4. verify: replays the recording and exits 1 on any difference, naming the field. Status, headers, redirects, JSON structure and bodies are compared.
5. Built for agents: init writes the porting loop into CLAUDE.md and AGENTS.md. Tested on Express, PHP, Python and Ruby apps. Free, MIT, one binary.

### Show HN (Tuesday, 8 PM to 9 PM)

Title: Show HN: go-anything – port a legacy web app to Go one verified route at a time

Link: github.com/tahmidbintaslim/go-anything

First comment: Hi HN, I built this after watching rewrites stall on proving the new version behaves like the old one. go-anything records real traffic through a local proxy, puts a Go server in front of the original app, and replays the recording against each ported route. A route passes only when status, content type, redirects, JSON structure and body match. Limits worth knowing: it only checks traffic you recorded, it doesn't reset your database between runs, and it doesn't check side effects like emails or queues, so recording against staging is the safe path. It's a single static binary with only the standard library and no telemetry. I'd love feedback on the verify rules and on stacks it fails on.

(Hacker News readers respond poorly to Product Hunt links and vote requests, so link GitHub and don't mention Product Hunt there.)

### Reddit, r/golang (optional)

Check the subreddit's rules first.

Title: I built a tool that ports web apps to Go route by route and verifies each one against recorded traffic

Body: Use the Show HN first comment, then ask which stacks people would try it on.

### Personal message

Hey \[name\], I'm launching go-anything on Product Hunt today. It helps port legacy web apps to Go one route at a time, checking each route against real recorded traffic. If you've lived through a rewrite, I'd value your honest take: \[Product Hunt link\]. Thanks.

### Thank-you post (Wednesday, Dec 23 after 2:59 PM)

Thank you to everyone who tried go-anything this week, on Product Hunt and elsewhere. \[What people asked for most\] is what I'm working on next.

### Replies you may need

- **What about database side effects?** It replays writes in their recorded order but doesn't reset your database or check emails, queues or other services. Record against staging.
- **Does it only work with coding agents?** No. You can port routes by hand; the verify loop works the same.
- **Which stacks?** Anything that speaks HTTP. Tested on Express 4, PHP 8.3, Python 3.13 and Ruby WEBrick.

## Marketing kit

### One-liner

Port your legacy web app to Go, one verified route at a time.

### Short description (under 260 characters)

go-anything records your app's real traffic, puts a Go front door in front of it, and verifies each ported route against the recording. Built for coding agents. One binary, free and MIT.

### Long description

Record your app's real traffic, put a Go front door in front of it, and port routes one by one. Each route is replayed against the recording and must answer exactly like the original, or verify names the field that differs. It compares status codes, content type, redirects, JSON structure and bodies, and replays writes in their recorded order.

It's tested on Express, PHP, Python and Ruby apps, and built for coding agents: init writes the porting loop into CLAUDE.md and AGENTS.md. It's one static binary using only the standard library, with no telemetry, free and MIT licensed.

### Key features

- record: real traffic, secrets redacted
- init: Go front door that proxies unported routes to the old app
- verify: exit 0 only on an exact match, field-level differences otherwise
- Agent-ready loop for Claude Code, Codex and Cursor
- One static binary, no telemetry

### Proof point

On one example Express app (4 vCPU Linux VM), the Go port served about 57,400 requests per second versus about 7,060 for one Express process, with p99 latency of 4.8 ms versus 19.6 ms. Data was in memory, so database-bound apps will see a smaller gap.

### Install

go install github.com/tahmidbintaslim/go-anything@latest (Go 1.24.7 or newer), or download a binary.

### Links

- Website: tahmidbintaslim.github.io/go-anything
- GitHub: github.com/tahmidbintaslim/go-anything
- Product Hunt: add the page link once it's live

### Visuals

- **Have:** thumbnail, 6 gallery images and a GIF on Product Hunt.
- **Make:** one terminal screenshot of verify naming a differing field, for X and HN readers.
