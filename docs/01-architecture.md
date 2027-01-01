# 01 · Architecture — Blue Lost & Found

```
[Vue 3 SPA (Vite)]  <--REST/JSON-->  [Go Fiber v2 API (:3001)]  <-->  [MongoDB: blue_lost_and_found]
   (Port 5173)                          (matching.go / seed.go)            (reports collection)
```

- **Frontend (`frontend/src/App.vue`):** Single-page Vue 3 app with 30-second report form, instant match cards, interactive campus hotspot map, and live report feed.
- **Backend (`backend/main.go`):** Go Fiber HTTP server handling CRUD, synonym-aware match scoring, reunion state updates, and hotspot/item analytics.
- **Database:** MongoDB Atlas database `blue_lost_and_found`, collection `reports`.
