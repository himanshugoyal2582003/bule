# BLUE · Lost and Found, Reinvented

Campus lost-and-found platform built with **Go (Fiber v2)**, **Vue 3 (Vite)**, and **MongoDB** (`blue_lost_and_found`).

## Features
- **30-Second Reporting:** Report lost or found items with quick-pick item and hotspot chips.
- **Smart Synonym Matching (Level 2):** Matches `"navy bottle"` to `"blue water bottle"`, `"grey hoodie"` to `"sweatshirt"`, and scores by item category, colour family, hotspot, brand, and description tokens.
- **Reunite Workflow:** One-click **Mark Reunited** updates both the lost and found reports.
- **150-Report Seed & Insights:** Auto-seeds 150 realistic campus reports on startup and surfaces the **Top 3 Most-Lost Items** and **Top 3 Hotspots**.
- **Interactive Campus Hotspot Map (Level 3):** Click any hotspot node to filter the live feed.

## Tech Stack
- **Backend:** Go 1.23, Fiber v2, official MongoDB Go Driver
- **Frontend:** Vue 3, Vite 6
- **Database:** MongoDB (`blue_lost_and_found`)

## Documentation
See the [`docs/`](./docs) folder for all 10 technical documents, [`START.md`](./START.md) for local setup, and [`DEPLOYMENT.md`](./DEPLOYMENT.md) for Render / Vercel / Netlify deployment.
