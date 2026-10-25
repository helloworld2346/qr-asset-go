package inventory

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"github.com/helloworld2346/qr-asset-go/internal/audit"
	dbgen "github.com/helloworld2346/qr-asset-go/internal/platform/db/gen"
	"github.com/helloworld2346/qr-asset-go/internal/platform/httpkit"
)

var (
	ErrSessionNotFound = httpkit.ErrNotFound.With("SESSION_NOT_FOUND", "inventory session not found")
	ErrSessionClosed   = httpkit.ErrBadRequest.With("SESSION_CLOSED", "inventory session is closed")
	ErrBadScope        = httpkit.ErrBadRequest.With("INVALID_SCOPE", "scope_type must be DEPARTMENT or CATEGORY")
	ErrBadFilter       = httpkit.ErrBadRequest.With("INVALID_FILTER", "filter_category_id only allowed with scope DEPARTMENT")
	ErrScopeNotFound   = httpkit.ErrNotFound.With("SCOPE_NOT_FOUND", "scope target not found")
	ErrAssetNotFound   = httpkit.ErrNotFound.With("ASSET_NOT_FOUND", "asset code not found")
	ErrAlreadyScanned  = httpkit.ErrConflict.With("ALREADY_SCANNED", "asset already scanned in this session")
	ErrScopeForbidden  = httpkit.ErrForbidden.With("FORBIDDEN", "cannot open session for this scope")
)

type Service struct {
	q   dbgen.Querier
	rec *audit.Recorder
}

// ---------- DTO ----------

type SessionInput struct {
	Name             string `json:"name" validate:"required"`
	ScopeType        string `json:"scope_type" validate:"required"`
	ScopeID          string `json:"scope_id" validate:"required"`
	FilterCategoryID string `json:"filter_category_id"` // optional, chỉ dùng với scope DEPARTMENT
}

type ScanInput struct {
	Code string `json:"code" validate:"required"`
}

type SessionResponse struct {
	ID               string     `json:"id"`
	Name             string     `json:"name"`
	ScopeType        string     `json:"scope_type"`
	ScopeID          string     `json:"scope_id"`
	FilterCategoryID string     `json:"filter_category_id,omitempty"`
	Status           string     `json:"status"`
	StartedBy        string     `json:"started_by"`
	CreatedAt        time.Time  `json:"created_at"`
	EndedAt          *time.Time `json:"ended_at,omitempty"`
}

type ScanResponse struct {
	ID           string    `json:"id"`
	AssetID      string    `json:"asset_id"`
	AssetCode    string    `json:"asset_code"`
	AssetName    string    `json:"asset_name"`
	IsUnexpected bool      `json:"is_unexpected"`
	ScannedBy    string    `json:"scanned_by"`
	CreatedAt    time.Time `json:"created_at"`
}

type ReportItem struct {
	AssetID string `json:"asset_id"`
	Code    string `json:"code"`
	Name    string `json:"name"`
	Status  string `json:"status"`
}

type ReportResponse struct {
	Session       SessionResponse `json:"session"`
	Missing       []ReportItem    `json:"missing"`    // chưa quét
	Scanned       []ScanResponse  `json:"scanned_ok"` // quét đúng phạm vi
	Unexpected    []ScanResponse  `json:"unexpected"` // quét nhưng ngoài phạm vi
	TotalExpected int64           `json:"total_expected"`
}

type ListResult struct {
	Items []SessionResponse `json:"items"`
	Page  int               `json:"page"`
	Size  int               `json:"size"`
	Total int64             `json:"total"`
}

// ---------- helpers ----------

func toNullString(s string) sql.NullString {
	if s == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: s, Valid: true}
}

func toSession(s dbgen.InventorySession) SessionResponse {
	r := SessionResponse{
		ID: s.ID, Name: s.Name, ScopeType: string(s.ScopeType), ScopeID: s.ScopeID,
		Status: string(s.Status), StartedBy: s.StartedBy, CreatedAt: s.CreatedAt,
	}
	if s.FilterCategoryID.Valid {
		r.FilterCategoryID = s.FilterCategoryID.String
	}
	if s.EndedAt.Valid {
		t := s.EndedAt.Time
		r.EndedAt = &t
	}
	return r
}

func toScan(s dbgen.ListSessionScansRow) ScanResponse {
	return ScanResponse{
		ID: s.ID, AssetID: s.AssetID, AssetCode: s.AssetCode, AssetName: s.AssetName,
		IsUnexpected: s.IsUnexpected, ScannedBy: s.ScannedBy, CreatedAt: s.CreatedAt,
	}
}

func checkScopeAccess(c httpkit.Claims, scopeType, scopeID string) error {
	if c.Role == "admin" {
		return nil
	}
	if scopeType == "DEPARTMENT" && scopeID != c.DepartmentID {
		return ErrScopeForbidden
	}
	return nil
}

// ---------- business ----------

func NewService(q dbgen.Querier, rec *audit.Recorder) *Service {
	return &Service{q: q, rec: rec}
}

func (s *Service) record(actor, action, entityID string, detail any) {
	if s.rec == nil {
		return
	}
	s.rec.Record(audit.Entry{
		ActorID: actor, Action: action,
		Entity: "inventory_session", EntityID: entityID, Detail: detail,
	})
}

func (s *Service) CreateSession(ctx context.Context, c httpkit.Claims, in SessionInput) (SessionResponse, error) {
	st := strings.ToUpper(in.ScopeType)
	if st != "DEPARTMENT" && st != "CATEGORY" {
		return SessionResponse{}, ErrBadScope
	}
	if err := checkScopeAccess(c, st, in.ScopeID); err != nil {
		return SessionResponse{}, err
	}
	if in.FilterCategoryID != "" && st != "DEPARTMENT" {
		return SessionResponse{}, ErrBadFilter
	}
	switch st {
	case "DEPARTMENT":
		if _, err := s.q.GetDepartmentByID(ctx, in.ScopeID); err != nil {
			return SessionResponse{}, ErrScopeNotFound
		}
	case "CATEGORY":
		if _, err := s.q.GetCategoryByID(ctx, in.ScopeID); err != nil {
			return SessionResponse{}, ErrScopeNotFound
		}
	}
	if in.FilterCategoryID != "" {
		if _, err := s.q.GetCategoryByID(ctx, in.FilterCategoryID); err != nil {
			return SessionResponse{}, ErrScopeNotFound
		}
	}
	id := httpkit.NewULID()
	err := s.q.CreateInventorySession(ctx, dbgen.CreateInventorySessionParams{
		ID: id, Name: in.Name, ScopeType: dbgen.InventorySessionsScopeType(st),
		ScopeID: in.ScopeID, StartedBy: c.UserID,
		FilterCategoryID: toNullString(in.FilterCategoryID),
	})
	if err != nil {
		return SessionResponse{}, err
	}
	s.record(c.UserID, "inventory.create_session", id, map[string]any{
		"name": in.Name, "scope_type": st, "scope_id": in.ScopeID,
		"filter_category_id": in.FilterCategoryID,
	})
	sess, _ := s.q.GetInventorySessionByID(ctx, id)
	return toSession(sess), nil
}

func (s *Service) ListSessions(ctx context.Context, c httpkit.Claims, scopeType, scopeID, q string, page, size int) (ListResult, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 20
	}
	if c.Role != "admin" {
		scopeType, scopeID = "DEPARTMENT", c.DepartmentID
	}
	like := ""
	if q != "" {
		like = "%" + q + "%"
	}
	total, err := s.q.CountInventorySessions(ctx, dbgen.CountInventorySessionsParams{
		Column1: scopeType, ScopeType: dbgen.InventorySessionsScopeType(scopeType),
		Column3: scopeID, ScopeID: scopeID,
		Column5: q, Name: like,
	})
	if err != nil {
		return ListResult{}, err
	}
	rows, err := s.q.ListInventorySessions(ctx, dbgen.ListInventorySessionsParams{
		Column1: scopeType, ScopeType: dbgen.InventorySessionsScopeType(scopeType),
		Column3: scopeID, ScopeID: scopeID,
		Column5: q, Name: like,
		Limit: int32(size), Offset: int32((page - 1) * size),
	})
	if err != nil {
		return ListResult{}, err
	}
	items := make([]SessionResponse, 0, len(rows))
	for _, r := range rows {
		items = append(items, toSession(r))
	}
	return ListResult{Items: items, Page: page, Size: size, Total: total}, nil
}

func (s *Service) GetSession(ctx context.Context, id string) (SessionResponse, error) {
	sess, err := s.q.GetInventorySessionByID(ctx, id)
	if err != nil {
		return SessionResponse{}, ErrSessionNotFound
	}
	return toSession(sess), nil
}

func (s *Service) CloseSession(ctx context.Context, id string) (SessionResponse, error) {
	sess, err := s.q.GetInventorySessionByID(ctx, id)
	if err != nil {
		return SessionResponse{}, ErrSessionNotFound
	}
	if sess.Status == dbgen.InventorySessionsStatusCLOSED {
		return SessionResponse{}, ErrSessionClosed
	}
	if err := s.q.CloseInventorySession(ctx, id); err != nil {
		return SessionResponse{}, err
	}
	actor := ""
	if cl := httpkit.ClaimsFrom(ctx); cl != nil {
		actor = cl.UserID
	}
	s.record(actor, "inventory.close_session", id, nil)
	sess, _ = s.q.GetInventorySessionByID(ctx, id)
	return toSession(sess), nil
}

func (s *Service) Scan(ctx context.Context, c httpkit.Claims, sessionID string, in ScanInput) (ScanResponse, error) {
	sess, err := s.q.GetInventorySessionByID(ctx, sessionID)
	if err != nil {
		return ScanResponse{}, ErrSessionNotFound
	}
	if sess.Status != dbgen.InventorySessionsStatusOPEN {
		return ScanResponse{}, ErrSessionClosed
	}
	a, err := s.q.GetAssetByCode(ctx, in.Code)
	if err != nil {
		return ScanResponse{}, ErrAssetNotFound
	}
	unexpected := false
	switch sess.ScopeType {
	case dbgen.InventorySessionsScopeTypeDEPARTMENT:
		unexpected = a.DepartmentID != sess.ScopeID
	case dbgen.InventorySessionsScopeTypeCATEGORY:
		unexpected = a.CategoryID != sess.ScopeID
	}
	if sess.FilterCategoryID.Valid && sess.FilterCategoryID.String != "" &&
		a.CategoryID != sess.FilterCategoryID.String {
		unexpected = true
	}
	err = s.q.InsertInventoryScan(ctx, dbgen.InsertInventoryScanParams{
		ID: httpkit.NewULID(), SessionID: sessionID, AssetID: a.ID,
		IsUnexpected: unexpected, ScannedBy: c.UserID,
	})
	if err != nil {
		if strings.Contains(err.Error(), "uq_scan") || strings.Contains(err.Error(), "Duplicate entry") {
			return ScanResponse{}, ErrAlreadyScanned
		}
		return ScanResponse{}, err
	}
	return ScanResponse{
		AssetID: a.ID, AssetCode: a.Code, AssetName: a.Name,
		IsUnexpected: unexpected, ScannedBy: c.UserID, CreatedAt: time.Now(),
	}, nil
}

func (s *Service) ListScans(ctx context.Context, sessionID string) ([]ScanResponse, error) {
	if _, err := s.q.GetInventorySessionByID(ctx, sessionID); err != nil {
		return nil, ErrSessionNotFound
	}
	rows, err := s.q.ListSessionScans(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	out := make([]ScanResponse, 0, len(rows))
	for _, r := range rows {
		out = append(out, toScan(r))
	}
	return out, nil
}

func (s *Service) Report(ctx context.Context, sessionID string) (ReportResponse, error) {
	sess, err := s.q.GetInventorySessionByID(ctx, sessionID)
	if err != nil {
		return ReportResponse{}, ErrSessionNotFound
	}
	filter := ""
	if sess.FilterCategoryID.Valid {
		filter = sess.FilterCategoryID.String
	}
	expected, err := s.q.ListExpectedAssets(ctx, dbgen.ListExpectedAssetsParams{
		Column1: string(sess.ScopeType), DepartmentID: sess.ScopeID,
		Column3: string(sess.ScopeType), CategoryID: sess.ScopeID,
		Column5: filter, CategoryID_2: filter,
	})
	if err != nil {
		return ReportResponse{}, err
	}
	scannedRows, err := s.q.ListSessionScans(ctx, sessionID)
	if err != nil {
		return ReportResponse{}, err
	}
	scannedOK := map[string]bool{}
	var scanned, unexpected []ScanResponse
	for _, r := range scannedRows {
		sr := toScan(r)
		if sr.IsUnexpected {
			unexpected = append(unexpected, sr)
		} else {
			scanned = append(scanned, sr)
			scannedOK[r.AssetID] = true
		}
	}
	var missing []ReportItem
	for _, e := range expected {
		if !scannedOK[e.ID] {
			missing = append(missing, ReportItem{
				AssetID: e.ID, Code: e.Code, Name: e.Name, Status: string(e.Status),
			})
		}
	}
	return ReportResponse{
		Session:       toSession(sess),
		Missing:       missing,
		Scanned:       scanned,
		Unexpected:    unexpected,
		TotalExpected: int64(len(expected)),
	}, nil
}
