# Contributing to BLUE · Lost and Found

1. Fork the repository and create a feature branch (`git checkout -b feat/your-feature`).
2. Keep backend changes in `backend/` (Go Fiber) and UI changes in `frontend/` (Vue 3).
3. Never commit `.env` files or real credentials—use `backend/.env.example`.
4. Test `go build .` in `backend/` and `npm run build` in `frontend/` before opening a pull request.
