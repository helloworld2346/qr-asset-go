# QR Asset Management — Backend  
  
Hệ thống quản lý tài sản bằng mã QR cho mạng LAN. Một binary Go duy nhất + MySQL 8, build static (`CGO_ENABLED=0`), deploy qua `scp` + systemd.  
  
## Tính năng  
  
- **Xác thực JWT**: login, refresh, logout (thu hồi token qua `invalidated_tokens`), đổi mật khẩu.  
- **Quản lý tài khoản** (admin): CRUD user, khóa/mở khóa, reset mật khẩu, cập nhật tài khoản. 3 role: `admin`, `editor`, `viewer`.  
- **Danh mục & thuộc tính**: định nghĩa category + attribute (kiểu `TEXT`, `NUMBER`, `SELECT`, `MULTI_SELECT`, `CASCADE_SELECT`...), gán attribute vào category.  
- **Tài sản**: CRUD, đổi trạng thái + lịch sử, scope theo đơn vị (editor/viewer chỉ thấy tài sản phòng mình). Mã tài sản dạng `A000001` (chữ cái theo đơn vị + 6 số tăng dần).  
- **QR & in tem**: sinh ảnh QR PNG, xuất PDF tem QR.  
- **Trang scan công khai** `/scan/{code}`: hiển thị thông tin tài sản (trạng thái tiếng Việt).  
- **Kiểm kê**: tạo phiên theo đơn vị hoặc danh mục (có lọc thêm danh mục trong 1 đơn vị), quét đối chiếu, báo cáo thiếu/dư.  
- **Audit log**: ghi lại các thao tác thay đổi (async).  
- **Thống kê**: số liệu tổng hợp.  
  
## Tech stack  
  
- Go 1.26  
- [chi v5](https://github.com/go-chi/chi) — HTTP router  
- [sqlc](https://sqlc.dev) — sinh code type-safe từ SQL (không dùng ORM)  
- MySQL 8 qua `go-sql-driver/mysql`  
- [golang-migrate](https://github.com/golang-migrate/migrate) — schema migration  
- `golang-jwt/jwt/v5` + `golang.org/x/crypto/bcrypt`  
- `skip2/go-qrcode` (QR PNG), `jung-kurt/gofpdf/v2` (PDF)  
- `oklog/ulid/v2` — ID chính (CHAR(26))  
- `log/slog` (stdlib)  
  
## Cấu trúc thư mục  
  
```text  
qr-asset-go/  
├── cmd/server/main.go          # entrypoint: load config → connect DB → wire router → serve  
├── internal/  
│   ├── platform/               # config, db (sqlc Queries), httpkit, logger  
│   ├── auth/                   # login, refresh, logout, change-password  
│   ├── account/                # CRUD user, lock/unlock, reset-password  
│   ├── catalog/                # category + attribute  
│   ├── department/             # đơn vị (prefix mã tài sản)  
│   ├── asset/                  # CRUD tài sản, status history, scope  
│   ├── scan/                   # trang public /scan/{code}  
│   ├── qr/                     # sinh QR PNG  
│   ├── print/                  # PDF tem QR  
│   ├── inventory/              # phiên kiểm kê + đối chiếu  
│   ├── stats/                  # thống kê  
│   └── audit/                  # audit log  
├── db/queries/                 # file .sql nguồn cho sqlc  
├── migrations/                 # golang-migrate: NNNN_name.up.sql / .down.sql  
├── .env.example  
├── Makefile  
└── go.mod  
```  
  
## Yêu cầu  
  
- Go 1.26+  
- MySQL 8.0+  
- [`migrate`](https://github.com/golang-migrate/migrate/tree/master/cmd/migrate) CLI (để chạy migration)  
- [`sqlc`](https://docs.sqlc.dev/en/latest/overview/install.html) CLI (chỉ cần khi sửa SQL)  
- Docker (tùy chọn, để chạy MySQL local)  
  
## Cấu hình  
  
Copy `.env.example` thành `.env` rồi chỉnh giá trị:  
  
```bash  
cp .env.example .env  
```  
  
| Biến | Mặc định | Mô tả |  
|---|---|---|  
| `APP_ENV` | `development` | môi trường chạy |  
| `APP_PORT` | `8080` | cổng HTTP |  
| `APP_PUBLIC_BASE_URL` | `http://localhost:8080` | base URL nhúng vào QR (đặt IP LAN khi deploy) |  
| `DB_DSN` | — (bắt buộc) | DSN MySQL, ví dụ `qr:qrpass123@tcp(localhost:3306)/qrasset?parseTime=true` |  
| `JWT_SIGNER_KEY` | — (bắt buộc) | khóa ký JWT, đặt chuỗi ngẫu nhiên dài |  
| `JWT_ACCESS_TTL_MINUTES` | `60` | thời hạn access token |  
| `JWT_REFRESH_TTL_HOURS` | `100` | thời hạn refresh token |  
| `UPLOAD_DIR` | `./uploads` | thư mục upload |  
| `QR_PAYLOAD` | `url` | `url` (QR chứa link `/scan/{code}`) hoặc `text` (QR chứa text `TS\|...`) |  
| `CORS_ORIGIN` | `*` | origin cho CORS |  
| `SEED_ADMIN_PASSWORD` | — | mật khẩu admin khởi tạo (≥ 8 ký tự) |  
  
> `DB_DSN` và `JWT_SIGNER_KEY` là bắt buộc — thiếu thì app không khởi động.  
  
## Chạy local  
  
```bash  
# 1. Khởi động MySQL bằng Docker (tùy chọn)  
make db-up  
  
# 2. Chạy migration  
make migrate-up  
  
# 3. Tạo tài khoản admin đầu tiên (cần SEED_ADMIN_PASSWORD trong .env)  
make seed-admin  
  
# 4. Chạy server  
make run  
```  
  
Server lắng nghe tại `http://localhost:8080`. Health check: `GET /healthz`, readiness: `GET /readyz`.  
  
## Các lệnh Makefile hữu ích  
  
| Lệnh | Mô tả |  
|---|---|  
| `make run` | chạy server (`go run ./cmd/server`) |  
| `make dev` | chạy với hot-reload (cần [`air`](https://github.com/air-verse/air)) |  
| `make build` | build binary static `qr-asset` |  
| `make build-linux` | build binary cho Linux x86_64 (`qr-asset-linux`) |  
| `make build-windows` | build binary cho Windows (`qr-asset.exe`) |  
| `make migrate-up` | chạy tất cả migration |  
| `make migrate-down` | rollback 1 migration |  
| `make migrate-create NAME=ten` | tạo cặp file migration mới |  
| `make seed-admin` | tạo tài khoản admin từ `SEED_ADMIN_PASSWORD` |  
| `make sqlc` | sinh lại code từ SQL (sau khi sửa file trong `db/queries/`) |  
| `make db-up` / `db-down` | start/stop MySQL container |  
| `make db-reset` | drop + tạo lại DB rồi migrate |  
| `make check` | `fmt` + `build` + `vet` (chạy trước khi commit) |  
  
## Quy trình đổi schema / SQL  
  
1. Sửa/thêm file trong `db/queries/*.sql` (và tạo migration nếu đổi cấu trúc bảng: `make migrate-create NAME=...`).  
2. `make migrate-up` để áp migration lên DB.  
3. `make sqlc` để sinh lại code trong `internal/platform/db/gen/`.  
4. `make check` phải sạch.  
  
> Lưu ý sqlc: thứ tự cột trong `SELECT` phải khớp thứ tự field trong struct sinh ra ở `models.go`, nếu không sqlc sẽ sinh ra row type riêng thay vì tái dùng struct model.  
  
## API  
  
Tất cả API nghiệp vụ nằm dưới prefix `/api/v1`. Trang scan công khai `/scan/{code}` nằm ngoài prefix và không cần auth.  
  
Phân quyền route:  
- Public: `POST /api/v1/auth/login`, `POST /api/v1/auth/refresh`.  
- Cần đăng nhập (mọi role): đọc tài sản, danh mục, QR, in tem, kiểm kê, thống kê, `GET /accounts/me`.  
- `admin` + `editor`: ghi tài sản (tạo/sửa/xóa, đổi status).  
- Chỉ `admin`: quản lý tài khoản, đơn vị, danh mục/thuộc tính, audit.  