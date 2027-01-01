# 04 · Data & Insights — Blue Lost & Found

`backend/seed.go` seeds **150 realistic fake reports** on startup when `reports` is empty:
- Weighted towards the **Top 3 Most-Lost Items** (`Water Bottle`, `ID Card`, `Charger`) and **Top 3 Hotspots** (`Main Library`, `Central Canteen`, `Block A Lecture Hall`).
- Includes anchor found items (`Blue Water Bottle`, `Grey Hoodie`, `Apple Charger`, `ID Card`) so Level 2 and the 90-minute gate work immediately.
- `GET /api/insights` aggregates canonical item counts and hotspot counts dynamically from MongoDB.
