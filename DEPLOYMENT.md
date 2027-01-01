# DEPLOYMENT · Blue Lost & Found

## Backend -> Render (Docker)
1. Push this repository to GitHub (`https://github.com/himanshugoyal2582003/bule.git`).
2. In Render, click **New + -> Blueprint** (or **Web Service**) and connect the repo.
3. Render reads [`render.yaml`](./render.yaml) and builds [`backend/Dockerfile`](./backend/Dockerfile).
4. Set environment variables in Render:
   - `PORT=3001`
   - `MONGODB_DB=blue_lost_and_found`
   - `MONGODB_URI=<your-mongodb-atlas-uri>`
   - `FRONTEND_URL=<your-vercel-or-netlify-url>`

## Frontend -> Vercel
1. Import the repo in Vercel and set **Root Directory** to `frontend`.
2. Vercel uses [`frontend/vercel.json`](./frontend/vercel.json) (`vite`, output `dist`).
3. Add Environment Variable: `VITE_API_URL=https://<your-render-service>.onrender.com`.

## Frontend -> Netlify
1. Connect the repo in Netlify with **Base directory** `frontend`.
2. Netlify uses [`frontend/netlify.toml`](./frontend/netlify.toml) (`npm run build`, publish `dist`).
3. Add Environment Variable: `VITE_API_URL=https://<your-render-service>.onrender.com`.
