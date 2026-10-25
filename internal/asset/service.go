package asset

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"regexp"
	"time"

	"github.com/helloworld2346/qr-asset-go/internal/audit"
	dbgen "github.com/helloworld2346/qr-asset-go/internal/platform/db/gen"
	"github.com/helloworld2346/qr-asset-go/internal/platform/httpkit"
)

var (
	ErrAssetNotFound      = httpkit.ErrNotFound.With("ASSET_NOT_FOUND", "asset not found")
	ErrCategoryNotFound   = httpkit.ErrNotFound.With("CATEGORY_NOT_FOUND", "category not found")
	ErrDepartmentNotFound = httpkit.ErrNotFound.With("DEPARTMENT_NOT_FOUND", "department not found")
	ErrBadAttributes      = httpkit.ErrBadRequest.With("INVALID_ATTRIBUTES", "attributes do not match category schema")
	ErrBadTransition      = httpkit.ErrBadRequest.With("INVALID_STATUS_TRANSITION", "status transition not allowed")
	ErrLiquidationAdmin   = httpkit.ErrForbidden.With("FORBIDDEN", "only admin can approve liquidation")
	ErrNameInUse          = httpkit.ErrConflict.With("ASSET_NAME_EXISTS", "asset name already exists in this category")
)

type Service struct {
	db  *sql.DB
	q   dbgen.Querier
	rec *audit.Recorder
}

func NewService(db *sql.DB, q dbgen.Querier, rec *audit.Recorder) *Service {
	return &Service{db: db, q: q, rec: rec}
}

func (s *Service) record(actor, action, entityID string, detail any) {
	if s.rec == nil {
		return
	}
	s.rec.Record(audit.Entry{
		ActorID: actor, Action: action,
		Entity: "asset", EntityID: entityID, Detail: detail,
	})
}

// ---------- DTO ----------

type AssetInput struct {
	Name         string          `json:"name" validate:"required"`
	CategoryID   string          `json:"category_id" validate:"required"`
	DepartmentID string          `json:"department_id"`
	Attributes   json.RawMessage `json:"attributes"`
}

type AssetUpdateInput struct {
	Name       string          `json:"name"`
	CategoryID string          `json:"category_id"`
	Attributes json.RawMessage `json:"attributes"`
}

type StatusChangeInput struct {
	Status string `json:"status" validate:"required"`
	Note   string `json:"note"`
}

type AssetResponse struct {
	ID               string            `json:"id"`
	Code             string            `json:"code"`
	Name             string            `json:"name"`
	CategoryID       string            `json:"category_id"`
	CategoryName     string            `json:"category_name,omitempty"`
	DepartmentID     string            `json:"department_id"`
	DepartmentName   string            `json:"department_name,omitempty"`
	Attributes       map[string]any    `json:"attributes,omitempty"`
	AttributesDetail []AttributeDetail `json:"attributes_detail,omitempty"`
	Status           string            `json:"status"`
	IsPrinted        bool              `json:"is_printed"`
	CreatedBy        string            `json:"created_by"`
	CreatedAt        time.Time         `json:"created_at"`
}

type HistoryResponse struct {
	ID        string    `json:"id"`
	OldStatus string    `json:"old_status,omitempty"`
	NewStatus string    `json:"new_status"`
	Note      string    `json:"note,omitempty"`
	ChangedBy string    `json:"changed_by"`
	CreatedAt time.Time `json:"created_at"`
}

type ListResult struct {
	Items []AssetResponse `json:"items"`
	Page  int             `json:"page"`
	Size  int             `json:"size"`
	Total int64           `json:"total"`
}

type AttributeDetail struct {
	Code      string `json:"code"`
	Name      string `json:"name"`
	DataType  string `json:"data_type"`
	Value     any    `json:"value"`
	SortOrder int32  `json:"sort_order"`
}

// ---------- helpers ----------

func (s *Service) enrichAttributes(ctx context.Context, categoryID string, attrs map[string]any) []AttributeDetail {
	if len(attrs) == 0 {
		return nil
	}
	rows, err := s.q.ListCategoryAttributes(ctx, categoryID)
	if err != nil {
		return nil
	}
	out := make([]AttributeDetail, 0, len(attrs))
	seen := map[string]bool{}
	for _, r := range rows {
		v, ok := attrs[r.Code]
		if !ok {
			continue
		}
		seen[r.Code] = true
		out = append(out, AttributeDetail{
			Code: r.Code, Name: r.Name, DataType: string(r.DataType),
			Value: v, SortOrder: r.SortOrder,
		})
	}

	for code, v := range attrs {
		if seen[code] {
			continue
		}
		out = append(out, AttributeDetail{
			Code: code, Name: code, DataType: "", Value: v, SortOrder: 1 << 30,
		})
	}
	return out
}

func toResponse(a dbgen.Asset, catName, deptName string) AssetResponse {
	r := AssetResponse{
		ID: a.ID, Code: a.Code, Name: a.Name, CategoryID: a.CategoryID,
		CategoryName: catName, DepartmentID: a.DepartmentID, DepartmentName: deptName,
		Status: string(a.Status), IsPrinted: a.IsPrinted,
		CreatedBy: a.CreatedBy, CreatedAt: a.CreatedAt,
	}
	if a.Attributes != nil {
		var m map[string]any
		if err := json.Unmarshal(*a.Attributes, &m); err == nil && len(m) > 0 {
			r.Attributes = m
		}
	}
	return r
}

func (s *Service) deptName(ctx context.Context, id string) string {
	d, err := s.q.GetDepartmentByID(ctx, id)
	if err != nil {
		return ""
	}
	return d.Name
}

func (s *Service) catName(ctx context.Context, id string) string {
	c, err := s.q.GetCategoryByID(ctx, id)
	if err != nil {
		return ""
	}
	return c.Name
}

func (s *Service) nextCode(ctx context.Context, deptID string) (string, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	qtx := dbgen.New(tx)
	row, err := qtx.LockDepartmentSeq(ctx, deptID)
	if err != nil {
		return "", err
	}
	if err := qtx.BumpDepartmentSeq(ctx, deptID); err != nil {
		return "", err
	}
	if err := tx.Commit(); err != nil {
		return "", err
	}
	return fmt.Sprintf("%s%06d", row.CodePrefix, row.CodeSeq+1), nil
}

// ---------- attribute schema validation ----------

type schemaAttr struct {
	code     string
	dataType dbgen.AttributesDataType
	required bool
	options  map[string]bool
	cascade  map[string]map[string]bool
	regex    *regexp.Regexp
}

func (s *Service) loadSchema(ctx context.Context, categoryID string) ([]schemaAttr, error) {
	if _, err := s.q.GetCategoryByID(ctx, categoryID); err != nil {
		return nil, ErrCategoryNotFound
	}
	rows, err := s.q.ListCategoryAttributes(ctx, categoryID)
	if err != nil {
		return nil, err
	}
	out := make([]schemaAttr, 0, len(rows))
	for _, r := range rows {
		sa := schemaAttr{code: r.Code, dataType: r.DataType, required: r.IsRequired}
		if r.Options != nil {
			if r.DataType == dbgen.AttributesDataTypeCASCADESELECT {
				var tree map[string][]string
				if json.Unmarshal(*r.Options, &tree) == nil {
					sa.cascade = map[string]map[string]bool{}
					for parent, children := range tree {
						set := map[string]bool{}
						for _, c := range children {
							set[c] = true
						}
						sa.cascade[parent] = set
					}
				}
			} else {
				var opts []string
				if json.Unmarshal(*r.Options, &opts) == nil {
					sa.options = map[string]bool{}
					for _, o := range opts {
						sa.options[o] = true
					}
				}
			}
		}
		if r.ValidationRegex.Valid && r.ValidationRegex.String != "" {
			if re, err := regexp.Compile(r.ValidationRegex.String); err == nil {
				sa.regex = re
			}
		}
		out = append(out, sa)
	}
	return out, nil
}

func validateAttributes(schema []schemaAttr, raw json.RawMessage) error {
	fields := map[string]string{}

	var values map[string]any
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &values); err != nil {
			return ErrBadAttributes.WithFields(map[string]string{"attributes": "must be a JSON object"})
		}
	}
	if values == nil {
		values = map[string]any{}
	}

	known := map[string]bool{}
	for _, sa := range schema {
		known[sa.code] = true
	}
	for k := range values {
		if !known[k] {
			fields[k] = "unknown attribute code"
		}
	}

	for _, sa := range schema {
		v, present := values[sa.code]
		if !present || v == nil {
			if sa.required {
				fields[sa.code] = "required"
			}
			continue
		}
		if msg := validateValue(sa, v); msg != "" {
			fields[sa.code] = msg
		}
	}

	if len(fields) > 0 {
		return ErrBadAttributes.WithFields(fields)
	}
	return nil
}

func validateValue(sa schemaAttr, v any) string {
	switch sa.dataType {
	case dbgen.AttributesDataTypeTEXT, dbgen.AttributesDataTypeTEXTAREA:
		if _, ok := v.(string); !ok {
			return "must be a string"
		}
	case dbgen.AttributesDataTypeNUMBER, dbgen.AttributesDataTypeDECIMAL:
		if _, ok := v.(float64); !ok {
			return "must be a number"
		}
	case dbgen.AttributesDataTypeBOOLEAN:
		if _, ok := v.(bool); !ok {
			return "must be a boolean"
		}
	case dbgen.AttributesDataTypeDATE:
		s, ok := v.(string)
		if !ok {
			return "must be a string"
		}
		if _, err := time.Parse("2006-01-02", s); err != nil {
			return "must be a date YYYY-MM-DD"
		}
	case dbgen.AttributesDataTypeDATETIME:
		s, ok := v.(string)
		if !ok {
			return "must be a string"
		}
		if _, err := time.Parse("2006-01-02 15:04:05", s); err != nil {
			if _, err2 := time.Parse(time.RFC3339, s); err2 != nil {
				return "must be a datetime"
			}
		}
	case dbgen.AttributesDataTypeSELECT:
		s, ok := v.(string)
		if !ok {
			return "must be a string"
		}
		if len(sa.options) > 0 && !sa.options[s] {
			return "must be one of the defined options"
		}
	case dbgen.AttributesDataTypeMULTISELECT:
		arr, ok := v.([]any)
		if !ok {
			return "must be an array of strings"
		}
		for _, item := range arr {
			s, ok := item.(string)
			if !ok || (len(sa.options) > 0 && !sa.options[s]) {
				return "must contain only defined options"
			}
		}
	case dbgen.AttributesDataTypeCASCADESELECT:
		m, ok := v.(map[string]any)
		if !ok {
			return "must be an object {parent, child}"
		}
		parent, ok1 := m["parent"].(string)
		child, ok2 := m["child"].(string)
		if !ok1 || !ok2 || parent == "" || child == "" {
			return "must contain string parent and child"
		}
		if len(sa.cascade) > 0 {
			children, exists := sa.cascade[parent]
			if !exists {
				return "parent is not a defined option"
			}
			if !children[child] {
				return "child does not belong to the selected parent"
			}
		}
	}
	if sa.regex != nil {
		s, ok := v.(string)
		if ok && !sa.regex.MatchString(s) {
			return fmt.Sprintf("must match %s", sa.regex.String())
		}
	}
	return ""
}

// ---------- status transitions ----------

var allowedTransitions = map[dbgen.AssetsStatus][]dbgen.AssetsStatus{
	dbgen.AssetsStatusINSTOCK: {
		dbgen.AssetsStatusINUSE, dbgen.AssetsStatusMAINTENANCE, dbgen.AssetsStatusPENDINGLIQUIDATION,
	},
	dbgen.AssetsStatusINUSE: {
		dbgen.AssetsStatusINSTOCK, dbgen.AssetsStatusMAINTENANCE,
		dbgen.AssetsStatusBROKEN, dbgen.AssetsStatusPENDINGLIQUIDATION,
	},
	dbgen.AssetsStatusMAINTENANCE: {
		dbgen.AssetsStatusINSTOCK, dbgen.AssetsStatusBROKEN,
	},
	dbgen.AssetsStatusBROKEN: {
		dbgen.AssetsStatusMAINTENANCE, dbgen.AssetsStatusPENDINGLIQUIDATION,
	},
	dbgen.AssetsStatusPENDINGLIQUIDATION: {
		dbgen.AssetsStatusINSTOCK, dbgen.AssetsStatusLIQUIDATED,
	},
	dbgen.AssetsStatusLIQUIDATED: {},
}

func canTransition(from, to dbgen.AssetsStatus) bool {
	for _, t := range allowedTransitions[from] {
		if t == to {
			return true
		}
	}
	return false
}

// ---------- business methods ----------

func scopeDept(c httpkit.Claims) string {
	if c.Role == "admin" {
		return ""
	}
	return c.DepartmentID
}

func (s *Service) MarkPrinted(ctx context.Context, c httpkit.Claims, ids []string) (int, error) {
	n := 0
	marked := make([]string, 0, len(ids))
	for _, id := range ids {
		a, err := s.q.GetAssetByID(ctx, id)
		if err != nil {
			continue
		}
		if d := scopeDept(c); d != "" && a.DepartmentID != d {
			continue
		}
		if err := s.q.MarkAssetPrinted(ctx, id); err != nil {
			return n, err
		}
		marked = append(marked, id)
		n++
	}
	if n > 0 {
		s.record(c.UserID, "asset.mark_printed", "", map[string]any{"ids": marked, "count": n})
	}
	return n, nil
}

func (s *Service) Create(ctx context.Context, c httpkit.Claims, in AssetInput) (AssetResponse, error) {
	dept := in.DepartmentID
	if c.Role != "admin" {
		dept = c.DepartmentID
	}
	if dept == "" {
		return AssetResponse{}, httpkit.ErrBadRequest.With("DEPARTMENT_REQUIRED", "department_id is required")
	}
	if _, err := s.q.GetDepartmentByID(ctx, dept); err != nil {
		return AssetResponse{}, ErrDepartmentNotFound
	}
	schema, err := s.loadSchema(ctx, in.CategoryID)
	if err != nil {
		return AssetResponse{}, err
	}
	if err := validateAttributes(schema, in.Attributes); err != nil {
		return AssetResponse{}, err
	}

	id := httpkit.NewULID()
	code, err := s.nextCode(ctx, dept)
	if err != nil {
		return AssetResponse{}, err
	}
	err = s.q.CreateAsset(ctx, dbgen.CreateAssetParams{
		ID: id, Code: code, Name: in.Name, CategoryID: in.CategoryID,
		DepartmentID: dept, Attributes: ptrRawJSON(in.Attributes),
		Status:    dbgen.AssetsStatusINSTOCK,
		CreatedBy: c.UserID,
	})
	if err != nil {
		return AssetResponse{}, err
	}
	_ = s.q.InsertStatusHistory(ctx, dbgen.InsertStatusHistoryParams{
		ID: httpkit.NewULID(), AssetID: id, OldStatus: sql.NullString{},
		NewStatus: "IN_STOCK", Note: sql.NullString{String: "created", Valid: true},
		ChangedBy: c.UserID,
	})
	s.record(c.UserID, "asset.create", id, map[string]any{
		"name": in.Name, "code": code, "category_id": in.CategoryID, "department_id": dept,
	})
	return toResponse(dbgen.Asset{
		ID: id, Code: code, Name: in.Name, CategoryID: in.CategoryID,
		DepartmentID: dept, Attributes: ptrRawJSON(in.Attributes),
		Status: dbgen.AssetsStatusINSTOCK, CreatedBy: c.UserID, CreatedAt: time.Now(),
	}, s.catName(ctx, in.CategoryID), s.deptName(ctx, dept)), nil
}

type ListFilter struct {
	DepartmentID string
	CategoryID   string
	Status       string
	Search       string
	Page, Size   int
}

func (s *Service) List(ctx context.Context, c httpkit.Claims, f ListFilter) (ListResult, error) {
	page, size := f.Page, f.Size
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 20
	}
	dept := f.DepartmentID
	if d := scopeDept(c); d != "" {
		dept = d
	}
	like := ""
	if f.Search != "" {
		like = "%" + f.Search + "%"
	}
	total, err := s.q.CountAssets(ctx, dbgen.CountAssetsParams{
		Column1: dept, DepartmentID: dept,
		Column3: f.CategoryID, CategoryID: f.CategoryID,
		Column5: f.Status, Status: dbgen.AssetsStatus(f.Status),
		Column7: f.Search, Name: like,
	})
	if err != nil {
		return ListResult{}, err
	}
	rows, err := s.q.ListAssets(ctx, dbgen.ListAssetsParams{
		Column1: dept, DepartmentID: dept,
		Column3: f.CategoryID, CategoryID: f.CategoryID,
		Column5: f.Status, Status: dbgen.AssetsStatus(f.Status),
		Column7: f.Search, Name: like,
		Limit: int32(size), Offset: int32((page - 1) * size),
	})
	if err != nil {
		return ListResult{}, err
	}
	names := map[string]string{}
	deptNames := map[string]string{}
	items := make([]AssetResponse, 0, len(rows))
	for _, a := range rows {
		cn, ok := names[a.CategoryID]
		if !ok {
			cn = s.catName(ctx, a.CategoryID)
			names[a.CategoryID] = cn
		}
		dn, ok := deptNames[a.DepartmentID]
		if !ok {
			dn = s.deptName(ctx, a.DepartmentID)
			deptNames[a.DepartmentID] = dn
		}
		items = append(items, toResponse(a, cn, dn))
	}
	return ListResult{Items: items, Page: page, Size: size, Total: total}, nil
}

func (s *Service) Get(ctx context.Context, c httpkit.Claims, id string) (AssetResponse, error) {
	a, err := s.q.GetAssetByID(ctx, id)
	if err != nil {
		return AssetResponse{}, ErrAssetNotFound
	}
	if d := scopeDept(c); d != "" && a.DepartmentID != d {
		return AssetResponse{}, ErrAssetNotFound
	}
	r := toResponse(a, s.catName(ctx, a.CategoryID), s.deptName(ctx, a.DepartmentID))
	r.AttributesDetail = s.enrichAttributes(ctx, a.CategoryID, r.Attributes)
	return r, nil
}

func (s *Service) GetByCode(ctx context.Context, c httpkit.Claims, code string) (AssetResponse, error) {
	a, err := s.q.GetAssetByCode(ctx, code)
	if err != nil {
		return AssetResponse{}, ErrAssetNotFound
	}
	if d := scopeDept(c); d != "" && a.DepartmentID != d {
		return AssetResponse{}, ErrAssetNotFound
	}
	r := toResponse(a, s.catName(ctx, a.CategoryID), s.deptName(ctx, a.DepartmentID))
	r.AttributesDetail = s.enrichAttributes(ctx, a.CategoryID, r.Attributes)
	return r, nil
}

func (s *Service) Update(ctx context.Context, c httpkit.Claims, id string, in AssetUpdateInput) (AssetResponse, error) {
	a, err := s.q.GetAssetByID(ctx, id)
	if err != nil {
		return AssetResponse{}, ErrAssetNotFound
	}
	if d := scopeDept(c); d != "" && a.DepartmentID != d {
		return AssetResponse{}, ErrAssetNotFound
	}
	name := a.Name
	if in.Name != "" {
		name = in.Name
	}
	cat := a.CategoryID
	if in.CategoryID != "" {
		cat = in.CategoryID
	}
	attrs := a.Attributes
	if len(in.Attributes) > 0 {
		schema, err := s.loadSchema(ctx, cat)
		if err != nil {
			return AssetResponse{}, err
		}
		if err := validateAttributes(schema, in.Attributes); err != nil {
			return AssetResponse{}, err
		}
		attrs = ptrRawJSON(in.Attributes)
	} else if cat != a.CategoryID {
		return AssetResponse{}, ErrBadAttributes
	}
	if err := s.q.UpdateAsset(ctx, dbgen.UpdateAssetParams{
		Name: name, CategoryID: cat, Attributes: attrs, ID: id,
	}); err != nil {
		return AssetResponse{}, err
	}
	s.record(c.UserID, "asset.update", id, map[string]any{"name": name, "category_id": cat})
	updated, _ := s.q.GetAssetByID(ctx, id)
	return toResponse(updated, s.catName(ctx, updated.CategoryID), s.deptName(ctx, updated.DepartmentID)), nil
}

func (s *Service) ChangeStatus(ctx context.Context, c httpkit.Claims, id string, in StatusChangeInput) (AssetResponse, error) {
	a, err := s.q.GetAssetByID(ctx, id)
	if err != nil {
		return AssetResponse{}, ErrAssetNotFound
	}
	if d := scopeDept(c); d != "" && a.DepartmentID != d {
		return AssetResponse{}, ErrAssetNotFound
	}
	to := dbgen.AssetsStatus(in.Status)
	if to == dbgen.AssetsStatusLIQUIDATED && c.Role != "admin" {
		return AssetResponse{}, ErrLiquidationAdmin
	}
	if !canTransition(a.Status, to) {
		return AssetResponse{}, ErrBadTransition.WithFields(map[string]string{
			"from": string(a.Status), "to": in.Status,
		})
	}
	if err := s.q.UpdateAssetStatus(ctx, dbgen.UpdateAssetStatusParams{Status: to, ID: id}); err != nil {
		return AssetResponse{}, err
	}
	_ = s.q.InsertStatusHistory(ctx, dbgen.InsertStatusHistoryParams{
		ID: httpkit.NewULID(), AssetID: id,
		OldStatus: sql.NullString{String: string(a.Status), Valid: true},
		NewStatus: string(to),
		Note:      sql.NullString{String: in.Note, Valid: in.Note != ""},
		ChangedBy: c.UserID,
	})
	s.record(c.UserID, "asset.status_change", id, map[string]any{
		"old_status": string(a.Status), "new_status": string(to), "note": in.Note,
	})
	updated, _ := s.q.GetAssetByID(ctx, id)
	return toResponse(updated, s.catName(ctx, updated.CategoryID), s.deptName(ctx, updated.DepartmentID)), nil
}

func (s *Service) Delete(ctx context.Context, c httpkit.Claims, id string) error {
	a, err := s.q.GetAssetByID(ctx, id)
	if err != nil {
		return ErrAssetNotFound
	}
	if d := scopeDept(c); d != "" && a.DepartmentID != d {
		return ErrAssetNotFound
	}
	if a.Status != dbgen.AssetsStatusINSTOCK {
		return httpkit.ErrBadRequest.With("ASSET_NOT_DELETABLE", "only IN_STOCK assets can be deleted")
	}
	if err := s.q.SoftDeleteAsset(ctx, id); err != nil {
		return err
	}
	s.record(c.UserID, "asset.delete", id, map[string]any{"name": a.Name, "code": a.Code})
	return nil
}

func (s *Service) History(ctx context.Context, c httpkit.Claims, id string) ([]HistoryResponse, error) {
	a, err := s.q.GetAssetByID(ctx, id)
	if err != nil {
		return nil, ErrAssetNotFound
	}
	if d := scopeDept(c); d != "" && a.DepartmentID != d {
		return nil, ErrAssetNotFound
	}
	rows, err := s.q.ListAssetStatusHistory(ctx, a.ID)
	if err != nil {
		return nil, err
	}
	out := make([]HistoryResponse, 0, len(rows))
	for _, r := range rows {
		out = append(out, HistoryResponse{
			ID: r.ID, OldStatus: r.OldStatus.String, NewStatus: r.NewStatus,
			Note: r.Note.String, ChangedBy: r.ChangedBy, CreatedAt: r.CreatedAt,
		})
	}
	return out, nil
}

func ptrRawJSON(r json.RawMessage) *json.RawMessage {
	if len(r) == 0 {
		return nil
	}
	cp := make([]byte, len(r))
	copy(cp, r)
	rm := json.RawMessage(cp)
	return &rm
}
