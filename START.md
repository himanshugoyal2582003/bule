# START · Blue Lost & Found

## Prerequisites
- Go 1.23+
- Node.js 20+
- MongoDB Atlas URI (configured in `backend/.env`)

## 1. Configure Environment
Copy `backend/.env.example` to `backend/.env` and set `MONGODB_URI`, `MONGODB_DB=blue_lost_and_found`, `PORT=3001`, and `FRONTEND_URL=http://localhost:5173`.

## 2. Run Backend (Go Fiber)
```powershell
cd backend
go mod tidy
go run .
```
On first boot, the server connects to `blue_lost_and_found` and seeds **150 lost & found reports**.
Health check: `http://localhost:3001/api/health`

## 3. Run Frontend (Vue 3)
```powershell
cd frontend
npm install
npm run dev
```
Open `http://localhost:5173`.

## 4. 90-Minute Gate Verification
1. Enter a lost item: `Grey Hoodie`, colour `Grey`, place `Main Library`, time `Yesterday 4 pm`.
2. Click **Submit LOST Report & Find Matches**.
3. Verify the screen shows the matching found `Grey Hoodie` at `Main Library` with a match score and **Mark Reunited** button.
