# 08 · Testing & 90-Minute Gate — Blue Lost & Found

## Smoke Test
```powershell
Invoke-RestMethod http://localhost:3001/api/health
Invoke-RestMethod http://localhost:3001/api/insights
```

## 90-Minute Gate Test
Submit via UI or `POST /api/reports`:
```json
{ "type": "lost", "item": "Grey Hoodie", "colour": "Grey", "place": "Main Library", "time": "Yesterday 4 pm" }
```
Expected: HTTP `201` with `matches[0].report.item == "Grey Hoodie"` and `score >= 80`.
