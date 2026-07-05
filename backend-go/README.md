# Support Ticket API - Go

Go replacement backend for the existing Node.js API.

The original `backend/` folder is kept untouched. This folder exposes the same main routes for the frontend:

- `POST /api/auth/register`
- `POST /api/auth/login`
- `POST /api/auth/logout`
- `GET /api/users/me`
- `PATCH /api/users/me`
- `GET /api/users`
- `GET /api/tickets`
- `POST /api/tickets`
- `GET /api/tickets/{id}`
- `PATCH /api/tickets/{id}`
- `DELETE /api/tickets/{id}`
- `POST /api/tickets/{id}/comments`
- `GET /api/admin/stats`

## Run

```bash
cd backend-go
go mod download
copy .env.example .env
go run ./cmd/seed
go run ./cmd/api
```

Backend: http://localhost:4000

## Test accounts

| Role | Email | Password |
| --- | --- | --- |
| user | user1@example.com | User1Secure!2026 |
| user | user2@example.com | User2Secure!2026 |
| admin | admin@example.com | AdminSecure!2026 |
