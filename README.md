# BLUE · Lost and Found, Reinvented

Campus lost-and-found platform built with **Go (Fiber v2)**, **Vue 3 (Vite)**, **MongoDB Atlas** (`blue_lost_and_found`), and **Gemini 2.5 Flash**.

## Live Deployment
- **Frontend (Netlify):** https://gla-blue-lost-found.netlify.app
- **Backend (Render):** https://bule.onrender.com (Health: `/api/health`)
- **Database:** MongoDB Atlas (`blue_lost_and_found`)
- **Walkthrough Video:** [docs/video/blue-demo.webm](./docs/video/blue-demo.webm)

## Screenshots

| Home & Campus Hotspot Map | 90-Minute Gate Match Results | Hotspot Filter |
|---|---|---|
| ![Home & Insights](./docs/img/01-home-insights.png) | ![Matches Gate](./docs/img/02-matches-gate.png) | ![Hotspot Filter](./docs/img/03-hotspot-filter.png) |

## Features
- **30-Second Reporting:** Report lost or found items with quick-pick item and hotspot chips.
- **Smart Synonym Matching (Level 2):** Matches `"navy bottle"` to `"blue water bottle"`, `"grey hoodie"` to `"sweatshirt"`, and scores by item category, colour family, hotspot, brand, and description tokens.
- **Reunite Workflow:** One-click **Mark Reunited** updates both the lost and found reports.
- **150-Report Seed & Insights:** Auto-seeds 150 realistic campus reports on startup and surfaces the **Top 3 Most-Lost Items** and **Top 3 Hotspots**.
- **Interactive Campus Hotspot Map (Level 3):** Click any hotspot node to filter the live feed.
- **Gemini AI Chat Assistant:** Floating **✨ Ask Gemini** widget (`POST /api/chat`) powered by `gemini-2.5-flash`.

## Tech Stack
- **Backend:** Go 1.23, Fiber v2, official MongoDB Go Driver
- **Frontend:** Vue 3, Vite 6
- **AI:** Google Gemini 2.5 Flash REST API
- **Database:** MongoDB (`blue_lost_and_found`)

## Documentation
- [START.md](./START.md) — Local setup & 90-minute gate verification
- [DEPLOYMENT.md](./DEPLOYMENT.md) — Render, Vercel & Netlify deployment guide
- [CONTRIBUTING.md](./CONTRIBUTING.md) · [LICENSE](./LICENSE) (MIT)
- [`docs/`](./docs):
  - [01-architecture.md](./docs/01-architecture.md) · [02-api-contract.md](./docs/02-api-contract.md) · [03-database-schema.md](./docs/03-database-schema.md) · [04-data-and-insights.md](./docs/04-data-and-insights.md) · [05-core-algorithms.md](./docs/05-core-algorithms.md)
  - [06-frontend-guide.md](./docs/06-frontend-guide.md) · [07-environment-config.md](./docs/07-environment-config.md) · [08-testing-and-gate.md](./docs/08-testing-and-gate.md) · [09-prompt-log-template.md](./docs/09-prompt-log-template.md) · [10-pitch-and-demo-script.md](./docs/10-pitch-and-demo-script.md)
