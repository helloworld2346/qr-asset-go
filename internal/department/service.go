package department

import (
	"context"
	"database/sql"
	"errors"

	"github.com/helloworld2346/qr-asset-go/internal/platform/db/gen"
	"github.com/helloworld2346/qr-asset-go/internal/platform/httpkit"
)

type Service struct {
	q dbgen.Querier
}

func NewService(q dbgen.Querier) *Service { return &Service{q: q} }

type UpsertInput struct {
	Name string `json:"name" validate:"required"`
	Code string `json:"code" validate:"required"`
}

type Response struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Code       string `json:"code"`
	CodePrefix string `json:"code_prefix"`
	CreatedAt  string `json:"created_at"`
}

type ListResult struct {
	Items []Response `json:"items"`
	Page  int        `json:"page"`
	Size  int        `json:"size"`
	Total int64      `json:"total"`
}

func toResponse(d dbgen.Department) Response {
	return Response{
		ID: d.ID, Name: d.Name, Code: d.Code,
		CodePrefix: d.CodePrefix,
		CreatedAt:  d.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

// prefixForIndex: 1->A, 26->Z, 27->AA, 28->AB...
func prefixForIndex(n int) string {
	s := ""
	for n > 0 {
		n--
		s = string(rune('A'+n%26)) + s
		n /= 26
	}
	return s
}

var ErrDeptExists = httpkit.New(409, "DEPARTMENT_EXISTS", "department code already exists")
var ErrDeptNotFound = httpkit.New(404, "DEPARTMENT_NOT_FOUND", "department not found")
var ErrDeptInUse = httpkit.New(409, "DEPARTMENT_IN_USE", "department still has users or assets")

func (s *Service) Create(ctx context.Context, in UpsertInput) (Response, error) {
	if _, err := s.q.GetDepartmentByCode(ctx, in.Code); err == nil {
		return Response{}, ErrDeptExists
	} else if !errors.Is(err, sql.ErrNoRows) {
		return Response{}, err
	}
	n, err := s.q.CountAllDepartments(ctx)
	if err != nil {
		return Response{}, err
	}
	id := httpkit.NewULID()
	if err := s.q.CreateDepartment(ctx, dbgen.CreateDepartmentParams{
		ID: id, Name: in.Name, Code: in.Code,
		CodePrefix: prefixForIndex(int(n) + 1),
	}); err != nil {
		return Response{}, err
	}
	return s.GetByID(ctx, id)
}

func (s *Service) GetByID(ctx context.Context, id string) (Response, error) {
	d, err := s.q.GetDepartmentByID(ctx, id)
	if err != nil {
		return Response{}, ErrDeptNotFound
	}
	return toResponse(d), nil
}

func (s *Service) List(ctx context.Context, page, size int, q string) (ListResult, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 200 {
		size = 20
	}
	like := ""
	if q != "" {
		like = "%" + q + "%"
	}
	total, err := s.q.CountDepartments(ctx, dbgen.CountDepartmentsParams{
		Column1: q, Name: like, Code: like,
	})
	if err != nil {
		return ListResult{}, err
	}
	rows, err := s.q.ListDepartments(ctx, dbgen.ListDepartmentsParams{
		Column1: q, Name: like, Code: like,
		Limit: int32(size), Offset: int32((page - 1) * size),
	})
	if err != nil {
		return ListResult{}, err
	}
	items := make([]Response, 0, len(rows))
	for _, d := range rows {
		items = append(items, toResponse(d))
	}
	return ListResult{Items: items, Page: page, Size: size, Total: total}, nil
}

func (s *Service) Update(ctx context.Context, id string, in UpsertInput) (Response, error) {
	if _, err := s.q.GetDepartmentByID(ctx, id); err != nil {
		return Response{}, ErrDeptNotFound
	}
	if existing, err := s.q.GetDepartmentByCode(ctx, in.Code); err == nil && existing.ID != id {
		return Response{}, ErrDeptExists
	}
	if err := s.q.UpdateDepartment(ctx, dbgen.UpdateDepartmentParams{
		ID: id, Name: in.Name, Code: in.Code,
	}); err != nil {
		return Response{}, err
	}
	return s.GetByID(ctx, id)
}

func (s *Service) Delete(ctx context.Context, id string) error {
	if _, err := s.q.GetDepartmentByID(ctx, id); err != nil {
		return ErrDeptNotFound
	}
	deptID := sql.NullString{String: id, Valid: true}
	if n, _ := s.q.CountUsersInDepartment(ctx, deptID); n > 0 {
		return ErrDeptInUse
	}
	if n, _ := s.q.CountAssetsInDepartment(ctx, id); n > 0 {
		return ErrDeptInUse
	}
	return s.q.DeleteDepartment(ctx, id)
}
