# 02 · API Contract — Blue Lost & Found

Base URL: `http://localhost:3001/api`

| Method | Endpoint | Description |
|---|---|---|
| `GET` | `/health` | Service health & DB name (`blue_lost_and_found`) |
| `GET` | `/reports` | List reports (`?type=lost\|found`, `?status=open\|reunited`, `?q=search`) |
| `POST` | `/reports` | Create lost/found report; returns `{ report, matches[] }` |
| `GET` | `/reports/:id/matches` | Recompute likely matches for an existing report |
| `PATCH` | `/reports/:id/reunite` | Mark report (and optional `matchedWith` ID) as `"reunited"` |
| `GET` | `/insights` | Return `topLostItems` (top 3), `topHotspots` (top 3), and `allHotspots` |
| `POST` | `/seed` | Reset and re-seed 150 realistic reports |
