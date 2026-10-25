# QR Asset Management — API Reference  
  
Base URL: `{APP_PUBLIC_BASE_URL}` (default `http://localhost:8080`)  
All API routes are prefixed with `/api/v1` except the public scan page (`/scan/{code}`) and health probes.  
  
## Conventions  
  
### Response envelope  
Success responses return the resource (or a `{ "message": "..." }` object for actions) with the HTTP status noted per endpoint.  
  
Errors always use this shape:  
  
```json  
{ "ok": false, "error": { "code": "ASSET_NOT_FOUND", "message": "asset not found", "fields": { "name": "required" } } }  
```  
  
`fields` is present only on validation errors (`VALIDATION_FAILED` / `BAD_REQUEST`).  
  
### Auth  
Send the access token on every protected route:  
  
```  
Authorization: Bearer <access_token>  
```  
  
### Pagination  
List endpoints accept `page` (default 1) and `size` (default 20, max 200 for most; max 100 for inventory sessions). They return:  
  
```json  
{ "items": [ ... ], "page": 1, "size": 20, "total": 42 }  
```  
  
### Roles  
Three roles: `admin`, `editor`, `viewer`.  
  
| Area | admin | editor | viewer |  
|------|-------|--------|--------|  
| Read assets / catalog / inventory / stats | ✅ | ✅ (own department) | ✅ (own department) |  
| Write assets (create/update/status/delete) | ✅ | ✅ (own department) | ❌ |  
| Accounts / departments / catalog write / audit | ✅ | ❌ | ❌ |  
  
Department scope: `editor`/`viewer` only see/act on assets where `department_id = user.department_id`; `admin` sees everything.  
</parameter>  
  
---  
  
## 1. Auth  
  
| Method | Path | Auth | Description |  
|--------|------|------|-------------|  
| POST | `/api/v1/auth/login` | public | Login, returns token pair |  
| POST | `/api/v1/auth/refresh` | public | Exchange refresh token for new pair |  
| POST | `/api/v1/auth/logout` | public | Invalidate a token (by jti) |  
| POST | `/api/v1/auth/introspect` | public | Check token validity |  
| PUT | `/api/v1/auth/change-password` | any logged-in | Change own password |  
  
**POST /auth/login**  
```json  
// request  
{ "username": "admin", "password": "secret123" }  
// 200  
{ "access_token": "...", "refresh_token": "...", "token_type": "Bearer", "expires_in": 3600 }  
```  
  
**POST /auth/refresh**  
```json  
{ "refresh_token": "..." }  
```  
  
**POST /auth/logout** / **POST /auth/introspect**  
```json  
{ "token": "..." }  
```  
  
**PUT /auth/change-password**  
```json  
{ "old_password": "...", "new_password": "..." }  
```  
  
---  
  
## 2. Accounts  
  
| Method | Path | Role | Description |  
|--------|------|------|-------------|  
| GET | `/api/v1/accounts/me` | any | Current user profile (includes `department_name`) |  
| GET | `/api/v1/accounts` | admin | List users (`?page&size&q`), each item includes `department_name` |  
| GET | `/api/v1/accounts/{id}` | admin | Get one user |  
| POST | `/api/v1/accounts` | admin | Create user |  
| PUT | `/api/v1/accounts/{id}` | admin | Update `full_name`, `role`, `department_id` |  
| POST | `/api/v1/accounts/{id}/lock` | admin | Lock account |  
| POST | `/api/v1/accounts/{id}/unlock` | admin | Unlock account |  
| POST | `/api/v1/accounts/{id}/reset-password` | admin | Reset password |  
| DELETE | `/api/v1/accounts/{id}` | admin | Soft delete |  
  
**UserResponse**  
```json  
{  
  "id": "01J...",  
  "username": "nguyenvana",  
  "full_name": "Nguyễn Văn A",  
  "role": "editor",  
  "department_id": "01J...",  
  "department_name": "Phòng ANM",  
  "is_locked": false,  
  "created_at": "2026-01-01T08:00:00Z"  
}  
```  
  
**POST /accounts**  
```json  
{ "username": "nguyenvana", "full_name": "Nguyễn Văn A", "password": "secret123", "role": "editor", "department_id": "01J..." }  
```  
  
**PUT /accounts/{id}**  
```json  
{ "full_name": "Nguyễn Văn A", "role": "viewer", "department_id": "01J..." }  
```  
`username` and `password` cannot be changed here (use reset-password for password).  
  
**POST /accounts/{id}/reset-password**  
```json  
{ "new_password": "newsecret123" }  
```  
  
Notes: non-admin roles (`editor`/`viewer`) require `department_id` → `422 DEPARTMENT_REQUIRED`. Password min length 8 → `422 PASSWORD_TOO_SHORT`.  
  
---  
  
## 3. Departments (admin only)  
  
| Method | Path | Description |  
|--------|------|-------------|  
| GET | `/api/v1/departments` | List (`?page&size&q`) |  
| POST | `/api/v1/departments` | Create |  
| GET | `/api/v1/departments/{id}` | Get one |  
| PUT | `/api/v1/departments/{id}` | Update name/code |  
| DELETE | `/api/v1/departments/{id}` | Soft delete (fails if still has users/assets) |  
  
**Response**  
```json  
{ "id": "01J...", "name": "Phòng ANM", "code": "ANM", "code_prefix": "A", "created_at": "2026-01-01T08:00:00Z" }  
```  
  
**POST/PUT body**  
```json  
{ "name": "Phòng ANM", "code": "ANM" }  
```  
  
`code_prefix` (A, B, C...) is assigned automatically on creation and drives the asset code scheme (see §9). Delete fails with `409 DEPARTMENT_IN_USE` if users/assets reference it.  
  
---  
  
## 4. Catalog — Attributes & Categories  
  
Read routes are available to any logged-in user; write routes are admin only.  
  
| Method | Path | Role | Description |  
|--------|------|------|-------------|  
| GET | `/api/v1/attributes` | any | List attributes (`?page&size&q`) |  
| POST | `/api/v1/attributes` | admin | Create attribute |  
| DELETE | `/api/v1/attributes/{id}` | admin | Delete (fails if used by a category) |  
| GET | `/api/v1/categories` | any | List categories (`?page&size&q`) |  
| GET | `/api/v1/categories/{id}` | any | Category detail with assigned attributes |  
| POST | `/api/v1/categories` | admin | Create category |  
| PUT | `/api/v1/categories/{id}` | admin | Update category |  
| DELETE | `/api/v1/categories/{id}` | admin | Delete category |  
| POST | `/api/v1/categories/{id}/attributes` | admin | Assign attribute to category |  
| DELETE | `/api/v1/categories/{id}/attributes/{attributeId}` | admin | Remove attribute from category |  
  
**Create attribute**  
```json  
{  
  "code": "cpu",  
  "name": "CPU",  
  "data_type": "SELECT",  
  "options": ["i5", "i7"],  
  "is_required": false,  
  "validation_regex": ""  
}  
```  
  
**data_type values and their `options` / asset `value` format:**  
  
| data_type | options (on attribute) | asset value |  
|-----------|------------------------|-------------|  
| `TEXT`, `TEXTAREA` | — | string |  
| `NUMBER`, `DECIMAL` | — | number |  
| `BOOLEAN` | — | true/false |  
| `DATE`, `DATETIME` | — | string |  
| `SELECT` | `["A","B"]` | `"A"` (string) |  
| `MULTI_SELECT` | `["A","B"]` | `["A","B"]` (array) |  
| `CASCADE_SELECT` | `{"Phòng ANM":["Ban Cơ yếu","Ban X"]}` (tree, each parent ≥1 child) | `{"parent":"Phòng ANM","child":"Ban Cơ yếu"}` (object) |  
  
`SELECT`/`MULTI_SELECT`/`CASCADE_SELECT` require non-empty `options`, otherwise `400 INVALID_OPTIONS`.  
  
---  
  
## 5. Assets  
  
Read: any logged-in user. Write: `admin` + `editor` (within their department scope).  
  
| Method | Path | Role | Description |  
|--------|------|------|-------------|  
| GET | `/api/v1/assets` | read | List (`?page&size&q&department_id&category_id&status`) |  
| GET | `/api/v1/assets/lookup/{code}` | read | Lookup by code |  
| GET | `/api/v1/assets/{id}` | read | Get one (includes `attributes_detail`) |  
| GET | `/api/v1/assets/{id}/history` | read | Status change history |  
| POST | `/api/v1/assets/mark-printed` | read | Mark labels as printed |  
| GET | `/api/v1/assets/{id}/qr.png` | read | QR PNG image |  
| POST | `/api/v1/assets` | write | Create |  
| PUT | `/api/v1/assets/{id}` | write | Update name/category/attributes |  
| PUT | `/api/v1/assets/{id}/status` | write | Change status |  
| DELETE | `/api/v1/assets/{id}` | write | Soft delete |  
  
**AssetResponse**  
```json  
{  
  "id": "01J...",  
  "code": "A000001",  
  "name": "Máy tính Fujitsu",  
  "category_id": "01J...",  
  "category_name": "Máy tính",  
  "department_id": "01J...",  
  "department_name": "Phòng ANM",  
  "attributes": { "cpu": "i7" },  
  "attributes_detail": [  
    { "code": "cpu", "name": "CPU", "data_type": "SELECT", "value": "i7", "sort_order": 0 }  
  ],  
  "status": "IN_STOCK",  
  "is_printed": false,  
  "created_by": "01J...",  
  "created_at": "2026-01-01T08:00:00Z"  
}  
```  
  
**POST /assets** (`department_id` optional — editors are forced to their own department)  
```json  
{ "name": "Máy tính Fujitsu", "category_id": "01J...", "department_id": "01J...", "attributes": { "cpu": "i7" } }  
```  
  
**PUT /assets/{id}/status**  
```json  
{ "status": "IN_USE", "note": "Cấp cho phòng A" }  
```  
  
**Status enum:** `IN_STOCK`, `IN_USE`, `MAINTENANCE`, `BROKEN`, `PENDING_LIQUIDATION`, `LIQUIDATED`.  
Only `admin` can approve liquidation transitions. Invalid transitions → `400 INVALID_STATUS_TRANSITION`. Attributes not matching the category schema → `400 INVALID_ATTRIBUTES`.  
  
---  
  
## 6. QR & Print  
  
| Method | Path | Role | Description |  
|--------|------|------|-------------|  
| GET | `/api/v1/assets/{id}/qr.png` | read | PNG QR image for one asset |  
| POST | `/api/v1/print/labels` | any | Generate a PDF of labels |  
  
**QR payload** depends on server config (`payload=url` default, or `text`):  
- `url`: `{APP_PUBLIC_BASE_URL}/scan/{code}`  
- `text`: `TS|A000001|Máy tính Fujitsu|Máy tính|Phòng ANM|Đang sử dụng` (status is rendered in Vietnamese)  
  
**POST /print/labels**  
```json  
{ "ids": ["01J...", "01J..."], "label_preset": "default", "copies": 1 }  
```  
Returns `application/pdf`. Empty `ids` → `400 NO_IDS`.  
  
---  
  
## 7. Inventory  
  
All logged-in roles; non-admin is forced to their own department scope.  
  
| Method | Path | Description |  
|--------|------|-------------|  
| POST | `/api/v1/inventory/sessions` | Create session |  
| GET | `/api/v1/inventory/sessions` | List (`?page&size&scope_type&scope_id`) |  
| GET | `/api/v1/inventory/sessions/{id}` | Get session |  
| POST | `/api/v1/inventory/sessions/{id}/close` | Close session |  
| POST | `/api/v1/inventory/sessions/{id}/scan` | Record a scan |  
| GET | `/api/v1/inventory/sessions/{id}/scans` | List scans |  
| GET | `/api/v1/inventory/sessions/{id}/report` | Missing / scanned / unexpected report |  
  
**Create session** (`scope_type` is `DEPARTMENT` or `CATEGORY`; `filter_category_id` optional, only valid with `DEPARTMENT` scope)  
```json  
{ "name": "Kiểm kê Q1 Phòng ANM", "scope_type": "DEPARTMENT", "scope_id": "01J...", "filter_category_id": "01J..." }  
```  
Passing `filter_category_id` with a non-`DEPARTMENT` scope → `400 INVALID_FILTER`.  
  
**Scan**  
```json  
{ "code": "A000001" }  
```  
Scanning an already-scanned asset → `409 ALREADY_SCANNED`. Unknown code → `404 ASSET_NOT_FOUND`. Scanning into a closed session → `400 SESSION_CLOSED`.  
  
**Report**  
```json  
{  
  "session": { "...": "..." },  
  "missing": [ { "asset_id": "...", "code": "A000002", "name": "...", "status": "IN_STOCK" } ],  
  "scanned": [ { "...": "..." } ],  
  "unexpected": [ { "...": "..." } ],  
  "total_expected": 10  
}  
```  
  
---  
  
## 8. Stats & Audit  
  
| Method | Path | Role | Description |  
|--------|------|------|-------------|  
| GET | `/api/v1/stats/dashboard` | any | Dashboard aggregates (scoped by role) |  
| GET | `/api/v1/audit` | admin | Audit log (`?page&size&actor_id&entity&action`) |  
  
---  
  
## 9. Public scan page  
  
| Method | Path | Auth | Description |  
|--------|------|------|-------------|  
| GET | `/scan/{code}` | public | Server-rendered HTML asset info page (status in Vietnamese) |  
  
This is not under `/api/v1`; it is the target of the `url` QR payload. Unknown code returns a 404 HTML page.  
  
---  
  
## 10. Asset code scheme  
  
Asset codes are `<letter prefix><6 digits>`, e.g. `A000001`. The letter prefix is fixed per department (first department created → `A`, second → `B`, ...). The 6-digit sequence runs independently per department (so `A000001` and `B000001` coexist). After `Z`, the scheme continues with two letters (`AA`, `AB`, ...).  
  
---  
  
## 11. Error codes  
  
| code | HTTP | Where |  
|------|------|-------|  
| `UNAUTHORIZED` | 401 | missing/invalid token |  
| `FORBIDDEN` | 403 | role/scope not allowed |  
| `NOT_FOUND` | 404 | generic |  
| `BAD_REQUEST` / `BAD_JSON` | 400 | malformed body |  
| `VALIDATION_FAILED` | 422 | field validation (with `fields`) |  
| `ACCOUNT_LOCKED` | 403 | login to locked account |  
| `USER_NOT_FOUND` | 404 | account ops |  
| `DEPARTMENT_REQUIRED` | 422 | editor/viewer without department |  
| `PASSWORD_TOO_SHORT` | 422 | password < 8 chars |  
| `DEPARTMENT_EXISTS` / `DEPARTMENT_NOT_FOUND` / `DEPARTMENT_IN_USE` | 409/404/409 | departments |  
| `ATTRIBUTE_EXISTS` / `ATTRIBUTE_NOT_FOUND` / `ATTRIBUTE_IN_USE` | 409/404/409 | attributes |  
| `CATEGORY_EXISTS` / `CATEGORY_NOT_FOUND` | 409/404 | categories |  
| `INVALID_OPTIONS` | 400 | SELECT-type attribute without options |  
| `ASSET_NOT_FOUND` | 404 | assets, qr, inventory scan |  
| `ASSET_NAME_EXISTS` | 409 | duplicate asset name in category |  
| `INVALID_ATTRIBUTES` | 400 | attributes don't match schema |  
| `INVALID_STATUS_TRANSITION` | 400 | disallowed status change |  
| `NO_IDS` | 400 | print labels with empty ids |  
| `SESSION_NOT_FOUND` / `SESSION_CLOSED` | 404/400 | inventory |  
| `INVALID_SCOPE` / `SCOPE_NOT_FOUND` | 400/404 | inventory |  
| `INVALID_FILTER` | 400 | filter_category_id on non-DEPARTMENT scope |  
| `ALREADY_SCANNED` | 409 | duplicate scan in session |