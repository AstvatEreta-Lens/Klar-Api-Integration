# Klar-Api-Integration Documentation

## 1️⃣ Loyverse API (Data Fetching)

| Action | Method | Endpoint | Query Parameters |
|--------|--------|----------|------------------|
| Daily Summary | GET | `/api/v1/loyverse/summary` | `store_id`, `date` |
| Top Products | GET | `/api/v1/loyverse/top-products` | `store_id`, `date`, `limit` |
| Employee Performance | GET | `/api/v1/loyverse/employee-performance` | `store_id`, `date` |
| Store Info | GET | `/api/v1/loyverse/store/:store_id` | - |
| Date Range Metrics | GET | `/api/v1/loyverse/metrics` | `store_id`, `start_date`, `end_date` |

---

## 2️⃣ ClickUp API (Task Management)

| Action | Method | Endpoint | Body / Path |
|--------|--------|----------|-------------|
| Create Task | POST | `/api/v1/clickup/tasks` | Query: `?list_id=...`<br>JSON Body: `{ "name": "...", "desc": "..." }` |
| Get Task Details | GET | `/api/v1/clickup/tasks/:task_id` | - |
| Update Task | PUT | `/api/v1/clickup/tasks/:task_id` | JSON Body |
| Add Comment | POST | `/api/v1/clickup/tasks/:task_id/comment` | JSON Body: `{ "comment": "..." }` |
| Assign Task | POST | `/api/v1/clickup/tasks/:task_id/assign` | JSON Body: `{ "user_id": 123 }` |

## Cara Menjalankan Server:
1. Pastikan dependencies terinstall: go mod tidy
2. Jalankan server: go run cmd/api/main.go
3. Server akan berjalan di port 8080 (default) atau sesuai konfigurasi .env

**_"‼️ Clone aja dulu ke local yaa, ini versi initial yang belum disesuain sama parameter yang ada di dokumentasi api masing-masing platform."_**
