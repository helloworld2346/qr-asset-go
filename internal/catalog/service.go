package catalog  
  
import (  
	"context"  
	"database/sql"  
	"encoding/json"  
	"errors"  
  
	"github.com/helloworld2346/qr-asset-go/internal/audit"  
	"github.com/helloworld2346/qr-asset-go/internal/platform/db/gen"  
	"github.com/helloworld2346/qr-asset-go/internal/platform/httpkit"  
)  
  
var (  
	ErrAttributeExists   = httpkit.New(409, "ATTRIBUTE_EXISTS", "attribute code already exists")  
	ErrAttributeNotFound = httpkit.New(404, "ATTRIBUTE_NOT_FOUND", "attribute not found")  
	ErrAttributeInUse    = httpkit.New(409, "ATTRIBUTE_IN_USE", "attribute is used by categories")  
	ErrCategoryExists    = httpkit.New(409, "CATEGORY_EXISTS", "category code already exists")  
	ErrCategoryNotFound  = httpkit.New(404, "CATEGORY_NOT_FOUND", "category not found")  
	ErrCategoryInUse     = httpkit.New(409, "CATEGORY_IN_USE", "category still has assets")  
	ErrBadDataType       = httpkit.New(422, "INVALID_DATA_TYPE", "invalid data_type")  
	ErrBadOptions        = httpkit.New(422, "INVALID_OPTIONS", "options must be a JSON array of strings for SELECT/MULTI_SELECT")  
)  
  
var validDataTypes = map[dbgen.AttributesDataType]bool{  
	dbgen.AttributesDataTypeTEXT:        true,  
	dbgen.AttributesDataTypeTEXTAREA:    true,  
	dbgen.AttributesDataTypeNUMBER:      true,  
	dbgen.AttributesDataTypeDECIMAL:     true,  
	dbgen.AttributesDataTypeBOOLEAN:     true,  
	dbgen.AttributesDataTypeDATE:        true,  
	dbgen.AttributesDataTypeDATETIME:    true,  
	dbgen.AttributesDataTypeSELECT:      true,  
	dbgen.AttributesDataTypeMULTISELECT: true,  
}  
  
type Service struct {  
	q   dbgen.Querier  
	rec *audit.Recorder  
}  
  
func NewService(q dbgen.Querier, rec *audit.Recorder) *Service {  
	return &Service{q: q, rec: rec}  
}  
  
// record ghi audit; actor lấy từ claims trong ctx (handler catalog không truyền claims).  
func (s *Service) record(ctx context.Context, action, entity, entityID string, detail any) {  
	if s.rec == nil {  
		return  
	}  
	actor := ""  
	if c := httpkit.ClaimsFrom(ctx); c != nil {  
		actor = c.UserID  
	}  
	s.rec.Record(audit.Entry{  
		ActorID: actor, Action: action,  
		Entity: entity, EntityID: entityID, Detail: detail,  
	})  
}  
  
// ---------- Attribute ----------  
  
type AttributeInput struct {  
	Code            string          `json:"code" validate:"required"`  
	Name            string          `json:"name" validate:"required"`  
	DataType        string          `json:"data_type" validate:"required"`  
	Options         json.RawMessage `json:"options"`  
	ValidationRegex string          `json:"validation_regex"`  
}  
  
type AttributeResponse struct {  
	ID              string          `json:"id"`  
	Code            string          `json:"code"`  
	Name            string          `json:"name"`  
	DataType        string          `json:"data_type"`  
	Options         json.RawMessage `json:"options,omitempty"`  
	ValidationRegex string          `json:"validation_regex,omitempty"`  
}  
  
func ptrRaw(r json.RawMessage) *json.RawMessage {  
	if len(r) == 0 {  
		return nil  
	}  
	return &r  
}  
  
func attrToResponse(a dbgen.Attribute) AttributeResponse {  
	re := AttributeResponse{  
		ID: a.ID, Code: a.Code, Name: a.Name, DataType: string(a.DataType),  
	}  
	if a.Options != nil && len(*a.Options) > 0 && string(*a.Options) != "null" {  
		re.Options = *a.Options  
	}  
	if a.ValidationRegex.Valid {  
		re.ValidationRegex = a.ValidationRegex.String  
	}  
	return re  
}  
  
func (s *Service) CreateAttribute(ctx context.Context, in AttributeInput) (AttributeResponse, error) {  
	dt := dbgen.AttributesDataType(in.DataType)  
	if !validDataTypes[dt] {  
		return AttributeResponse{}, ErrBadDataType  
	}  
	if dt == dbgen.AttributesDataTypeSELECT || dt == dbgen.AttributesDataTypeMULTISELECT {  
		var opts []string  
		if err := json.Unmarshal(in.Options, &opts); err != nil || len(opts) == 0 {  
			return AttributeResponse{}, ErrBadOptions  
		}  
	}  
	if _, err := s.q.GetAttributeByCode(ctx, in.Code); err == nil {  
		return AttributeResponse{}, ErrAttributeExists  
	} else if !errors.Is(err, sql.ErrNoRows) {  
		return AttributeResponse{}, err  
	}  
	id := httpkit.NewULID()  
	err := s.q.CreateAttribute(ctx, dbgen.CreateAttributeParams{  
		ID: id, Code: in.Code, Name: in.Name, DataType: dt,  
		Options:         ptrRaw(in.Options),  
		ValidationRegex: sql.NullString{String: in.ValidationRegex, Valid: in.ValidationRegex != ""},  
	})  
	if err != nil {  
		return AttributeResponse{}, err  
	}  
	s.record(ctx, "attribute.create", "attribute", id, map[string]any{  
		"code": in.Code, "name": in.Name, "data_type": in.DataType,  
	})  
	a, err := s.q.GetAttributeByID(ctx, id)  
	if err != nil {  
		return AttributeResponse{}, err  
	}  
	return attrToResponse(a), nil  
}  
  
func (s *Service) ListAttributes(ctx context.Context, page, size int, q string) (ListResult[AttributeResponse], error) {  
	page, size = normalizePage(page, size)  
	like := likePattern(q)  
	total, err := s.q.CountAttributes(ctx, dbgen.CountAttributesParams{  
		Column1: q, Name: like, Code: like,  
	})  
	if err != nil {  
		return ListResult[AttributeResponse]{}, err  
	}  
	rows, err := s.q.ListAttributes(ctx, dbgen.ListAttributesParams{  
		Column1: q, Name: like, Code: like,  
		Limit: int32(size), Offset: int32((page - 1) * size),  
	})  
	if err != nil {  
		return ListResult[AttributeResponse]{}, err  
	}  
	items := make([]AttributeResponse, 0, len(rows))  
	for _, a := range rows {  
		items = append(items, attrToResponse(a))  
	}  
	return ListResult[AttributeResponse]{Items: items, Page: page, Size: size, Total: total}, nil  
}  
  
func (s *Service) DeleteAttribute(ctx context.Context, id string) error {  
	if _, err := s.q.GetAttributeByID(ctx, id); err != nil {  
		return ErrAttributeNotFound  
	}  
	if n, _ := s.q.CountCategoryAttributeUsage(ctx, id); n > 0 {  
		return ErrAttributeInUse  
	}  
	if err := s.q.DeleteAttribute(ctx, id); err != nil {  
		return err  
	}  
	s.record(ctx, "attribute.delete", "attribute", id, nil)  
	return nil  
}  
  
// ---------- Category ----------  
  
type CategoryInput struct {  
	Name string `json:"name" validate:"required"`  
	Code string `json:"code" validate:"required"`  
}  
  
type CategoryResponse struct {  
	ID             string                  `json:"id"`  
	Name           string                  `json:"name"`  
	Code           string                  `json:"code"`  
	AttributeCount int64                   `json:"attribute_count"`  
	Attributes     []CategoryAttributeView `json:"attributes,omitempty"`  
}  
  
type CategoryAttributeView struct {  
	AttributeID  string          `json:"attribute_id"`  
	Code         string          `json:"code"`  
	Name         string          `json:"name"`  
	DataType     string          `json:"data_type"`  
	Options      json.RawMessage `json:"options,omitempty"`  
	IsRequired   bool            `json:"is_required"`  
	DefaultValue string          `json:"default_value,omitempty"`  
	SortOrder    int32           `json:"sort_order"`  
}  
  
func catToResponse(c dbgen.Category, count int64, attrs []CategoryAttributeView) CategoryResponse {  
	return CategoryResponse{ID: c.ID, Name: c.Name, Code: c.Code, AttributeCount: count, Attributes: attrs}  
}  
  
func (s *Service) CreateCategory(ctx context.Context, in CategoryInput) (CategoryResponse, error) {  
	if _, err := s.q.GetCategoryByCode(ctx, in.Code); err == nil {  
		return CategoryResponse{}, ErrCategoryExists  
	} else if !errors.Is(err, sql.ErrNoRows) {  
		return CategoryResponse{}, err  
	}  
	id := httpkit.NewULID()  
	if err := s.q.CreateCategory(ctx, dbgen.CreateCategoryParams{  
		ID: id, Name: in.Name, Code: in.Code,  
	}); err != nil {  
		return CategoryResponse{}, err  
	}  
	s.record(ctx, "category.create", "category", id, map[string]any{"name": in.Name, "code": in.Code})  
	return s.GetCategoryDetail(ctx, id)  
}  
  
func (s *Service) GetCategoryDetail(ctx context.Context, id string) (CategoryResponse, error) {  
	c, err := s.q.GetCategoryByID(ctx, id)  
	if err != nil {  
		return CategoryResponse{}, ErrCategoryNotFound  
	}  
	attrs, err := s.listCategoryAttributeViews(ctx, id)  
	if err != nil {  
		return CategoryResponse{}, err  
	}  
	return catToResponse(c, int64(len(attrs)), attrs), nil  
}  
  
func (s *Service) ListCategories(ctx context.Context, page, size int, q string) (ListResult[CategoryResponse], error) {  
	page, size = normalizePage(page, size)  
	like := likePattern(q)  
	total, err := s.q.CountCategories(ctx, dbgen.CountCategoriesParams{  
		Column1: q, Name: like, Code: like,  
	})  
	if err != nil {  
		return ListResult[CategoryResponse]{}, err  
	}  
	rows, err := s.q.ListCategories(ctx, dbgen.ListCategoriesParams{  
		Column1: q, Name: like, Code: like,  
		Limit: int32(size), Offset: int32((page - 1) * size),  
	})  
	if err != nil {  
		return ListResult[CategoryResponse]{}, err  
	}  
	items := make([]CategoryResponse, 0, len(rows))  
	for _, c := range rows {  
		items = append(items, CategoryResponse{  
			ID: c.ID, Name: c.Name, Code: c.Code, AttributeCount: c.AttributeCount,  
		})  
	}  
	return ListResult[CategoryResponse]{Items: items, Page: page, Size: size, Total: total}, nil  
}  
  
func (s *Service) UpdateCategory(ctx context.Context, id string, in CategoryInput) (CategoryResponse, error) {  
	if _, err := s.q.GetCategoryByID(ctx, id); err != nil {  
		return CategoryResponse{}, ErrCategoryNotFound  
	}  
	if existing, err := s.q.GetCategoryByCode(ctx, in.Code); err == nil && existing.ID != id {  
		return CategoryResponse{}, ErrCategoryExists  
	}  
	if err := s.q.UpdateCategory(ctx, dbgen.UpdateCategoryParams{  
		ID: id, Name: in.Name, Code: in.Code,  
	}); err != nil {  
		return CategoryResponse{}, err  
	}  
	s.record(ctx, "category.update", "category", id, map[string]any{"name": in.Name, "code": in.Code})  
	return s.GetCategoryDetail(ctx, id)  
}  
  
func (s *Service) DeleteCategory(ctx context.Context, id string) error {  
	if _, err := s.q.GetCategoryByID(ctx, id); err != nil {  
		return ErrCategoryNotFound  
	}  
	if n, _ := s.q.CountAssetsInCategory(ctx, id); n > 0 {  
		return ErrCategoryInUse  
	}  
	if err := s.q.DeleteCategory(ctx, id); err != nil {  
		return err  
	}  
	s.record(ctx, "category.delete", "category", id, nil)  
	return nil  
}  
  
// ---------- Category attribute assignment ----------  
  
type AssignAttributeInput struct {  
	AttributeID  string `json:"attribute_id" validate:"required"`  
	IsRequired   bool   `json:"is_required"`  
	DefaultValue string `json:"default_value"`  
	SortOrder    int32  `json:"sort_order"`  
}  
  
func (s *Service) AssignAttribute(ctx context.Context, categoryID string, in AssignAttributeInput) (CategoryResponse, error) {  
	if _, err := s.q.GetCategoryByID(ctx, categoryID); err != nil {  
		return CategoryResponse{}, ErrCategoryNotFound  
	}  
	if _, err := s.q.GetAttributeByID(ctx, in.AttributeID); err != nil {  
		return CategoryResponse{}, ErrAttributeNotFound  
	}  
	err := s.q.UpsertCategoryAttribute(ctx, dbgen.UpsertCategoryAttributeParams{  
		CategoryID:   categoryID,  
		AttributeID:  in.AttributeID,  
		IsRequired:   in.IsRequired,  
		DefaultValue: sql.NullString{String: in.DefaultValue, Valid: in.DefaultValue != ""},  
		SortOrder:    in.SortOrder,  
	})  
	if err != nil {  
		return CategoryResponse{}, err  
	}  
	s.record(ctx, "category.assign_attribute", "category", categoryID, map[string]any{  
		"attribute_id": in.AttributeID, "is_required": in.IsRequired,  
	})  
	return s.GetCategoryDetail(ctx, categoryID)  
}  
  
func (s *Service) RemoveAttribute(ctx context.Context, categoryID, attributeID string) (CategoryResponse, error) {  
	if _, err := s.q.GetCategoryByID(ctx, categoryID); err != nil {  
		return CategoryResponse{}, ErrCategoryNotFound  
	}  
	if err := s.q.RemoveCategoryAttribute(ctx, dbgen.RemoveCategoryAttributeParams{  
		CategoryID: categoryID, AttributeID: attributeID,  
	}); err != nil {  
		return CategoryResponse{}, err  
	}  
	s.record(ctx, "category.remove_attribute", "category", categoryID, map[string]any{  
		"attribute_id": attributeID,  
	})  
	return s.GetCategoryDetail(ctx, categoryID)  
}  
  
func (s *Service) listCategoryAttributeViews(ctx context.Context, categoryID string) ([]CategoryAttributeView, error) {  
	rows, err := s.q.ListCategoryAttributes(ctx, categoryID)  
	if err != nil {  
		return nil, err  
	}  
	views := make([]CategoryAttributeView, 0, len(rows))  
	for _, r := range rows {  
		v := CategoryAttributeView{  
			AttributeID: r.AttributeID, Code: r.Code, Name: r.Name,  
			DataType: string(r.DataType), IsRequired: r.IsRequired,  
			SortOrder: r.SortOrder,  
		}  
		if r.Options != nil && len(*r.Options) > 0 && string(*r.Options) != "null" {  
			v.Options = *r.Options  
		}  
		if r.DefaultValue.Valid {  
			v.DefaultValue = r.DefaultValue.String  
		}  
		views = append(views, v)  
	}  
	return views, nil  
}  
  
// ---------- shared ----------  
  
type ListResult[T any] struct {  
	Items []T   `json:"items"`  
	Page  int   `json:"page"`  
	Size  int   `json:"size"`  
	Total int64 `json:"total"`  
}  
  
func normalizePage(page, size int) (int, int) {  
	if page < 1 {  
		page = 1  
	}  
	if size < 1 || size > 200 {  
		size = 20  
	}  
	return page, size  
}  
  
func likePattern(q string) string {  
	if q == "" {  
		return ""  
	}  
	return "%" + q + "%"  
}