# PROJECT RULES — QR ASSET MANAGEMENT BACKEND (LAN)

## 1. Stack & Runtime Target

- Go `1.23.x` (pin trong `go.mod` + `toolchain` directive)
- chi `v5.2.1` — HTTP router (chuẩn `net/http`)
- sqlc `v1.31.1` — sinh type-safe code từ SQL (KHÔNG dùng ORM)
- go-sql-driver/mysql `1.9.0` — MySQL 8
- golang-migrate/migrate `4.18.2` — schema migration
- golang-jwt/jwt `v5.2.1` — access/refresh token
- golang.org/x/crypto — bcrypt password hash
- go-playground/validator `v10.24.0` — validate request struct
- caarlos0/env `v11.3.1` — config từ environment variables
- skip2/go-qrcode — sinh QR PNG
- gofpdf `v2.17.3` — xuất PDF tem QR / biên bản
- xuri/excelize `v2.9.0` — import/export Excel
- swaggo/swag `v1.16.4` — Swagger UI từ Go comment
- oklog/ulid `v2.1.1` — ID chính (CHAR(26), sortable, khó đoán)
- log/slog — **stdlib**, không dùng lib log ngoài

**Pin version cụ thể trong `go.mod` — không `replace` linh tinh, không `latest`.**

- **Target environment:** Linux x86_64 (VMWare), MySQL `8.0+`, chạy 1 binary + systemd.
- `CGO_ENABLED=0` — build static binary, deploy bằng `scp`.
- Frontend React build nhúng vào binary qua `embed.FS`.

---

## 2. Kiến trúc tổng thể

```text
qr-asset-go/
├── cmd/
│   └── server/main.go          # entrypoint: load config → connect DB → wire router → serve
├── internal/
│   ├── platform/
│   │   ├── config/             # env parsing (caarlos0/env)
│   │   ├── db/                 # connection pool, sqlc Queries
│   │   ├── httpkit/            # response helpers, error map, middleware chain
│   │   └── logger/             # slog setup
│   ├── auth/                   # login, refresh, logout (invalidate), change-password
│   ├── account/                # CRUD user, lock/unlock, admin reset-password
│   ├── catalog/                # category + attribute definition, gán attribute vào category
│   ├── asset/                  # CRUD tài sản, status, status history, department scope
│   ├── assignment/             # cấp phát / thu hồi tài sản cho cán bộ
│   ├── scan/                   # public resolve /scan/{code}
│   ├── qr/                     # generate PNG qua go-qrcode
│   ├── print/                  # PDF tem QR, biên bản bàn giao/kiểm kê
│   ├── inventory/              # phiên kiểm kê + đối chiếu
│   ├── importexport/           # Excel template, bulk import, export báo cáo
│   └── audit/                  # audit log
├── migrations/                 # golang-migrate: NNNN_name.up.sql / .down.sql
├── api/                        # openapi/output swag (generated — không sửa tay)
├── web/                        # frontend React build output (embed)
├── scripts/                    # build.sh, migrate.sh
├── .env.example                # COMMIT — không giá trị nhạy cảm
├── .gitignore
└── go.mod / go.sum
```

- **Rule:** package theo domain (feature), KHÔNG chia theo tầng chung chung (`controllers/`, `services/` chung).
- Mỗi domain package tự chứa: `handler.go` (HTTP) → `service.go` (business) → `store.go` (sqlc queries). Domain không gọi internals của domain khác — đi qua interface export.

---

## 3. Database & Migration

- Migration bắt buộc: mọi thay đổi schema = file migration mới trong `migrations/`. **Cấm `ddl-auto`/sửa DB tay.**
- Quy ước tên: `000001_init.up.sql` / `000001_init.down.sql`. Down migration phải viết được và test kỹ.
- PK = `CHAR(26)` **ULID** (sortable, khó đoán). `assets.code` riêng = `CHAR(12)` nanoid đưa vào QR.
- Naming: table `snake_case` số nhiều. Cột chuẩn bảng nghiệp vụ: `created_at` + `is_deleted`; bảng log/history chỉ `created_at`, không `is_deleted`.
- **Dynamic attributes: JSON column** trên `assets` (xem Section 7) — KHÔNG dùng EAV value table.
- Index bắt buộc: `assets.code` UNIQUE, `assets.department_id`, `assets.category_id`, `assets.status`, `assignments.asset_id`, `asset_status_histories.asset_id`, `inventory_scans (session_id, asset_id)` UNIQUE.

### Schema

```sql
users(  
  id            CHAR(26) PK,  
  username      VARCHAR(64) UNIQUE NOT NULL,  
  full_name     VARCHAR(128) NOT NULL,  
  password_hash VARCHAR(72) NOT NULL,          -- bcrypt  
  role          ENUM('admin','editor','viewer') NOT NULL,  
  department_id CHAR(26) NULL,                  -- admin có thể NULL  
  is_locked     TINYINT(1) NOT NULL DEFAULT 0,  
  created_at    DATETIME NOT NULL,  
  is_deleted    TINYINT(1) NOT NULL DEFAULT 0,  
  INDEX(department_id)  
)

departments(
  id          CHAR(26) PK,
  name        VARCHAR(128) NOT NULL,
  code        VARCHAR(32) UNIQUE NOT NULL,
  created_at  DATETIME NOT NULL,
  is_deleted  TINYINT(1) NOT NULL DEFAULT 0
)

locations(
  id            CHAR(26) PK,
  name          VARCHAR(128) NOT NULL,
  department_id CHAR(26) NULL,                  -- NULL = dùng chung
  created_at    DATETIME NOT NULL,
  is_deleted    TINYINT(1) NOT NULL DEFAULT 0
)

categories(                                -- admin-owned, dùng chung
  id          CHAR(26) PK,
  name        VARCHAR(128) NOT NULL,
  code        VARCHAR(32) UNIQUE NOT NULL,
  created_at  DATETIME NOT NULL,
  is_deleted  TINYINT(1) NOT NULL DEFAULT 0
)

attributes(                                -- kho định nghĩa thuộc tính
  id               CHAR(26) PK,
  code             VARCHAR(64) UNIQUE NOT NULL,  -- immutable sau khi có data
  name             VARCHAR(128) NOT NULL,
  data_type        ENUM('TEXT','TEXTAREA','NUMBER','DECIMAL','BOOLEAN',
                        'DATE','DATETIME','SELECT','MULTI_SELECT') NOT NULL,
  options          JSON NULL,                   -- ["A","B"] cho SELECT
  validation_regex VARCHAR(255) NULL,
  created_at       DATETIME NOT NULL,
  is_deleted       TINYINT(1) NOT NULL DEFAULT 0
)

category_attributes(                       -- bộ thuộc tính của 1 category
  category_id   CHAR(26) NOT NULL,
  attribute_id  CHAR(26) NOT NULL,
  is_required   TINYINT(1) NOT NULL DEFAULT 0,
  default_value VARCHAR(255) NULL,
  sort_order    INT NOT NULL DEFAULT 0,
  PK(category_id, attribute_id)
)

assets(
  id            CHAR(26) PK,
  code          CHAR(12) UNIQUE NOT NULL,      -- nanoid trong QR
  name          VARCHAR(128) NOT NULL,
  category_id   CHAR(26) NOT NULL,
  department_id CHAR(26) NOT NULL,
  location_id   CHAR(26) NULL,
  attributes    JSON NULL,                     -- dynamic fields, xem Section 7
  status        ENUM('IN_STOCK','IN_USE','MAINTENANCE','BROKEN',
                     'PENDING_LIQUIDATION','LIQUIDATED')
                NOT NULL DEFAULT 'IN_STOCK',
  is_printed    TINYINT(1) NOT NULL DEFAULT 0,
  created_by    CHAR(26) NOT NULL,
  created_at    DATETIME NOT NULL,
  is_deleted    TINYINT(1) NOT NULL DEFAULT 0,
  INDEX(category_id), INDEX(department_id), INDEX(status)
)

asset_status_histories(
  id          CHAR(26) PK,
  asset_id    CHAR(26) NOT NULL,
  old_status  VARCHAR(24) NULL,                -- NULL = tạo mới
  new_status  VARCHAR(24) NOT NULL,
  note        VARCHAR(255) NULL,
  changed_by  CHAR(26) NOT NULL,
  created_at  DATETIME NOT NULL,
  INDEX(asset_id)
)

assignments(                               -- cấp phát / thu hồi
  id             CHAR(26) PK,
  asset_id       CHAR(26) NOT NULL,
  assignee_name  VARCHAR(128) NOT NULL,
  assignee_code  VARCHAR(32) NULL,
  assigned_by    CHAR(26) NOT NULL,
  assigned_at    DATETIME NOT NULL,
  returned_at    DATETIME NULL,                -- NULL = đang giữ
  note           VARCHAR(255) NULL,
  INDEX(asset_id)
  -- 1 asset chỉ 1 assignment mở: enforce trong transaction ở service layer
)

invalidated_tokens(
  jti        CHAR(36) PK,
  expires_at DATETIME NOT NULL                 -- cron dọn theo expires_at
)

inventory_sessions(
  id         CHAR(26) PK,
  name       VARCHAR(128) NOT NULL,
  scope_type ENUM('DEPARTMENT','LOCATION','CATEGORY') NOT NULL,
  scope_id   CHAR(26) NOT NULL,
  status     ENUM('OPEN','CLOSED') NOT NULL DEFAULT 'OPEN',
  started_by CHAR(26) NOT NULL,
  created_at DATETIME NOT NULL,
  ended_at   DATETIME NULL
)

inventory_scans(
  id            CHAR(26) PK,
  session_id    CHAR(26) NOT NULL,
  asset_id      CHAR(26) NOT NULL,
  is_unexpected TINYINT(1) NOT NULL DEFAULT 0,  -- ngoài phạm vi/đã thanh lý
  scanned_by    CHAR(26) NOT NULL,
  created_at    DATETIME NOT NULL,
  UNIQUE(session_id, asset_id)                  -- quét trùng bỏ qua
)

audit_logs(
  id         CHAR(26) PK,
  actor_id   CHAR(26) NOT NULL,
  action     VARCHAR(48) NOT NULL,             -- asset.create, asset.status_change...
  entity     VARCHAR(32) NOT NULL,
  entity_id  CHAR(26) NOT NULL,
  detail     JSON NULL,
  created_at DATETIME NOT NULL,
  INDEX(entity, entity_id), INDEX(actor_id), INDEX(created_at)
)
```

---

## 4. API Conventions

- Base path `/api/v1`. Route theo domain:

```text
POST   /api/v1/auth/login | /refresh | /logout | /introspect
PUT    /api/v1/auth/change-password
GET /api/v1/accounts/me | POST /accounts | GET /accounts | GET /accounts/{id}  
       POST /accounts/{id}/lock | /unlock           # admin only  
       POST /accounts/{id}/reset-password           # admin only
GET|POST|DELETE /api/v1/categories[/...]
       POST /categories/{id}/attributes
GET|POST|DELETE /api/v1/attributes[/...]
GET|POST|PUT|DELETE /api/v1/assets[/...]
       GET  /assets/{id}/qr?size=                   # PNG
       POST /assets/{id}/print | /assign | /return
       PATCH /assets/{id}/status                    # + PENDING_LIQUIDATION flow
       GET  /assets/{id}/history
POST   /api/v1/assets/import                        # Excel bulk
GET    /api/v1/assets/export                        # Excel
POST   /api/v1/print/labels                         # PDF tem hàng loạt
GET    /api/v1/scan/{code}                          # PUBLIC — read-only basic info
POST|GET /api/v1/inventory/sessions[/{id}]
       POST /sessions/{id}/scan | /sessions/{id}/close
GET    /api/v1/audit                                # admin only
```

- **Response envelope** (tối giản):

```jsonc
// thành công
{ "ok": true, "data": { ... } }
// lỗi
{ "ok": false, "error": { "code": "ASSET_NOT_FOUND", "message": "...", "fields": { "name": "required" } } }
```

- List endpoint luôn phân trang: `{ "items": [...], "page": 1, "size": 20, "total": N }` trong `data`. Query `?page=&size=&q=&category_id=&status=&location_id=`. **Cấm trả full list.**
- Lỗi business: `error.code` = mã nội bộ tập trung trong `platform/httpkit` (SNAKE_CASE). HTTP status đúng ngữ nghĩa (400/401/403/404/409/422/500).
- Mọi request body qua `validator` tag; lỗi validate → `422` + `error.fields` chi tiết từng field.

---

## 5. Auth, JWT & Phân quyền (LAN)

- Access token 60 phút, refresh token 100 giờ. Logout = lưu JTI vào `invalidated_tokens` (cron dọn theo `expires_at`).
- Claims: `sub` = user id (ULID), `role`, `department_id`.
- 3 role: `admin` (toàn quyền quản trị đơn vị), `editor` (cán bộ nghiệp vụ trong phòng), `viewer` (chỉ xem). Phòng ban (`department_id`) là **dữ liệu scope**, không phải role.  
- **Ma trận quyền:**  
  - `admin`: toàn quyền — accounts, departments, categories, attributes, audit, duyệt thanh lý, và mọi thao tác asset/kiểm kê trên tất cả phòng.  
  - `editor`: CRUD tài sản + đổi status + kiểm kê + in tem (giới hạn trong phòng mình); **không** quản lý accounts/departments/categories/attributes/audit.  
  - `viewer`: chỉ đọc (GET tài sản/kiểm kê/tổng quan), quét mã QR, và **in tem** (`POST /print/labels`); **mọi** POST/PUT/DELETE asset đều 403.  
- Middleware `RequireRole("admin")` cho: accounts management, departments, catalog (categories/attributes) cấu hình, audit, approve liquidation.  
- Middleware chặn `viewer` ở các route ghi asset (POST/PUT/DELETE /assets, status, kiểm kê mutation) — chỉ `admin`/`editor` qua được.  
- **Department scope:** `editor`/`viewer` chỉ thao tác/đọc asset `department_id = user.department_id`; `admin` thấy hết. Enforce ở query (`WHERE department_id = ?`) — không filter sau khi select.  
- `PENDING_LIQUIDATION` → `LIQUIDATED` chỉ admin duyệt; editor chỉ được đề nghị.
- bcrypt cost 10. `JWT_SIGNER_KEY` từ env — không hardcode, không default.
- Admin seed: `--seed-admin` đọc pass từ env `SEED_ADMIN_PASSWORD`; không `admin/admin` mặc định.
- CORS: FE cùng origin (embed) → không cần; dev tách port whitelist `localhost:5173` qua env.

---

## 6. QR & In ấn

- **Payload QR = URL**: `{APP_PUBLIC_BASE_URL}/scan/{code}`. Không nhúng dữ liệu thô.
- `code` = nanoid 12 ký tự, khó đoán — không số tăng dần.
- `GET /assets/{id}/qr?size=` → `image/png` (go-qrcode, EC level M, margin 1).
- **In tem PDF**: `POST /print/labels` nhận asset ids + `label_preset` (A4-3x8, tem cuộn...) → gofpdf sinh lưới tem QR + tên + code + đơn vị. Sau in client gọi mark-printed hàng loạt.
- Biên bản: `GET /assignments/{id}/handover.pdf`, `GET /inventory/sessions/{id}/report.pdf`.

---

## 7. Dynamic Fields (JSON attributes)

- `assets.attributes` (JSON): `{ "so_hieu": "S-001", "ngay_kiem_dinh": "2025-01-01", ... }` — toàn bộ field động trong 1 cột.
- `attributes` + `category_attributes` giữ vai trò **schema definition**: validate + required + default + sort_order + options khi render form.
- **Attribute code là immutable** sau khi category có data — đổi code = tạo attribute mới.
- **Validate ở service** (port từ bản Spring):
  - key không thuộc bộ category → reject `ATTRIBUTE_NOT_ALLOWED`
  - `is_required` thiếu/blank → `ATTRIBUTE_MISSING_REQUIRED`; blank lấy `default_value`
  - theo `data_type`: NUMBER→int, DECIMAL→float, BOOLEAN→true/false, DATE/DATETIME→ISO, SELECT/MULTI_SELECT→trong `options` (multi = chuỗi `a,b`)
  - `validation_regex` nếu có
- **Filter theo field động** (vd số hiệu súng): mặc định `JSON_EXTRACT`; trường hay filter → thêm generated column + index qua migration:
  ```sql
  so_hieu VARCHAR(64) GENERATED ALWAYS AS
    (JSON_UNQUOTE(JSON_EXTRACT(attributes, '$.so_hieu'))) VIRTUAL,
  INDEX(so_hieu)
  ```
- Response cho FE: `attributes` trả object nguyên vẹn — không mảng join.

---

## 8. Nghiệp vụ chính

- **Status flow**: `IN_STOCK → IN_USE → MAINTENANCE → IN_USE | BROKEN → PENDING_LIQUIDATION → LIQUIDATED`. Ghi `asset_status_histories` mọi lần đổi kèm `note` + `changed_by`. Sang `BROKEN`/`PENDING_LIQUIDATION` **bắt buộc note**.
- **Assignment**: 1 asset chỉ 1 assignment mở (`returned_at IS NULL`) — check trong transaction. Thu hồi set `returned_at` + status mới.
- **Kiểm kê**: tạo session (scope = DEPARTMENT|LOCATION|CATEGORY) → snapshot → mỗi quét ghi `inventory_scans` (`is_unexpected` nếu ngoài phạm vi/đã thanh lý; trùng → ignore qua UNIQUE) → close → báo cáo thiếu/thừa.
- **Bulk import**: Excel theo template category → validate từng dòng → trả lỗi theo dòng → dòng hợp lệ commit 1 transaction.

---

## 9. Config & Environment

```text
APP_ENV=development|production
APP_PORT=8080
APP_PUBLIC_BASE_URL=http://192.168.x.x:8080
DB_DSN=user:pass@tcp(127.0.0.1:3306)/qrasset?parseTime=true
JWT_SIGNER_KEY=...
JWT_ACCESS_TTL_MINUTES=60
JWT_REFRESH_TTL_HOURS=100
UPLOAD_DIR=./uploads
SEED_ADMIN_PASSWORD=...          # chỉ khi --seed-admin
```

- `.env.example` commit; `.env` thật **KHÔNG commit**. Production đọc env từ systemd `EnvironmentFile=`.
- Thiếu `JWT_SIGNER_KEY`/`DB_DSN` → fail fast khi boot.

---

## 10. Logging, Error & Audit

- `slog` JSON; level theo `APP_ENV` (dev=debug, prod=info). Middleware log: method, path, status, latency, user id. **Không log password/token.**
- Panic recovery middleware → 500 + request id.
- **Audit log** mọi mutation (create/update/delete/assign/status/login fail): `actor, action, entity, entity_id, detail`. Ghi async qua buffered channel.
- Health: `GET /healthz` + `/readyz` (ping DB).

---

## 11. Code Quality

- `gofmt` + `go vet` + `staticcheck` pass; `golangci-lint` chạy được.
- `internal/` giữ package private; exported API tối thiểu.
- Wrap error `fmt.Errorf("context: %w", err)`; error domain tập trung `platform/httpkit/errors.go` map `code` → HTTP status. Handler không panic, không trả lỗi thô.
- `ctx` truyền từ handler → service → store; multi-write dùng `Queries.WithTx` (status+history, import, assign).
- Comment ngắn, tiếng Anh cho exported; swagger comment trên handler.

---

## 12. Testing & Definition of Done

- Unit test: attribute validator (JSON), status-flow transitions, department-scope queries, QR payload, ulid/nanoid gen.
- Integration test (MySQL local/testcontainers): auth flow, create asset + validate attributes JSON, assign/return, inventory session, liquidation approval.
- FE mock toggle (`VITE_USE_MOCK`) vẫn hoạt động — contract ổn định từ đầu.

```text
✓ go build ./... pass, binary CGO_ENABLED=0
✓ golangci-lint + vet pass
✓ migrate up/down sạch trên MySQL sạch
✓ Envelope {ok,data|error} + pagination + error.code thống nhất
✓ Role check + department scope có test chứng minh
✓ QR payload = URL /scan/{code}; code khó đoán; PDF tem đúng khổ
✓ attributes JSON validate theo category definition
✓ Status history + audit log ghi đủ actor
✓ Không secret trong repo; .env.example đủ biến
✓ /healthz, /readyz, /swagger/index.html hoạt động
```
