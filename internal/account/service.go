package account

import (
	"context"
	"database/sql"
	"errors"

	"golang.org/x/crypto/bcrypt"

	"github.com/helloworld2346/qr-asset-go/internal/audit"
	dbgen "github.com/helloworld2346/qr-asset-go/internal/platform/db/gen"
	"github.com/helloworld2346/qr-asset-go/internal/platform/httpkit"
)

type Service struct {
	q   dbgen.Querier
	rec *audit.Recorder
}

func NewService(q dbgen.Querier, rec *audit.Recorder) *Service {
	return &Service{q: q, rec: rec}
}

type CreateInput struct {
	Username     string `json:"username" validate:"required,min=3"`
	FullName     string `json:"full_name" validate:"required"`
	Password     string `json:"password" validate:"required,min=8"`
	Role         string `json:"role" validate:"required,oneof=admin editor viewer"`
	DepartmentID string `json:"department_id" validate:"omitempty"`
}

type UpdateInput struct {
	FullName     string `json:"full_name" validate:"required"`
	Role         string `json:"role" validate:"required,oneof=admin editor viewer"`
	DepartmentID string `json:"department_id" validate:"omitempty"`
}

type UserResponse struct {
	ID             string `json:"id"`
	Username       string `json:"username"`
	FullName       string `json:"full_name"`
	Role           string `json:"role"`
	DepartmentID   string `json:"department_id,omitempty"`
	DepartmentName string `json:"department_name,omitempty"`
	IsLocked       bool   `json:"is_locked"`
	CreatedAt      string `json:"created_at"`
}

type ListResult struct {
	Items []UserResponse `json:"items"`
	Page  int            `json:"page"`
	Size  int            `json:"size"`
	Total int64          `json:"total"`
}

func toResponse(u dbgen.User) UserResponse {
	dept := ""
	if u.DepartmentID.Valid {
		dept = u.DepartmentID.String
	}
	return UserResponse{
		ID: u.ID, Username: u.Username, FullName: u.FullName, Role: string(u.Role),
		DepartmentID: dept, IsLocked: u.IsLocked,
		CreatedAt: u.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

func (s *Service) Create(ctx context.Context, in CreateInput) (UserResponse, error) {
	if in.Role != "admin" && in.DepartmentID == "" {
		return UserResponse{}, httpkit.New(422, "DEPARTMENT_REQUIRED", "user accounts require department_id")
	}
	if _, err := s.q.GetUserByUsername(ctx, in.Username); err == nil {
		return UserResponse{}, httpkit.ErrUserExists
	} else if !errors.Is(err, sql.ErrNoRows) {
		return UserResponse{}, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), 10)
	if err != nil {
		return UserResponse{}, err
	}
	id := httpkit.NewULID()
	err = s.q.CreateUser(ctx, dbgen.CreateUserParams{
		ID:           id,
		Username:     in.Username,
		FullName:     in.FullName,
		PasswordHash: string(hash),
		Role:         dbgen.UsersRole(in.Role),
		DepartmentID: sql.NullString{String: in.DepartmentID, Valid: in.DepartmentID != ""},
	})
	if err != nil {
		return UserResponse{}, err
	}
	s.record(ctx, "account.create", id, map[string]any{
		"username": in.Username, "full_name": in.FullName, "role": in.Role, "department_id": in.DepartmentID,
	})
	return s.GetByID(ctx, id)
}

func (s *Service) GetByID(ctx context.Context, id string) (UserResponse, error) {
	u, err := s.q.GetUserByID(ctx, id)
	if err != nil {
		return UserResponse{}, httpkit.ErrUserNotFound
	}
	res := toResponse(u)
	if u.DepartmentID.Valid {
		if d, err := s.q.GetDepartmentByID(ctx, u.DepartmentID.String); err == nil {
			res.DepartmentName = d.Name
		}
	}
	return res, nil
}

func (s *Service) Update(ctx context.Context, id string, in UpdateInput) (UserResponse, error) {
	if in.Role != "admin" && in.DepartmentID == "" {
		return UserResponse{}, httpkit.New(422, "DEPARTMENT_REQUIRED", "user accounts require department_id")
	}
	if _, err := s.q.GetUserByID(ctx, id); err != nil {
		return UserResponse{}, httpkit.ErrUserNotFound
	}
	if err := s.q.UpdateUser(ctx, dbgen.UpdateUserParams{
		ID:           id,
		FullName:     in.FullName,
		Role:         dbgen.UsersRole(in.Role),
		DepartmentID: sql.NullString{String: in.DepartmentID, Valid: in.DepartmentID != ""},
	}); err != nil {
		return UserResponse{}, err
	}
	s.record(ctx, "account.update", id, map[string]any{
		"full_name": in.FullName, "role": in.Role, "department_id": in.DepartmentID,
	})
	return s.GetByID(ctx, id)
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
	total, err := s.q.CountUsers(ctx, dbgen.CountUsersParams{
		Column1: q, Username: like, FullName: like,
	})
	if err != nil {
		return ListResult{}, err
	}
	rows, err := s.q.ListUsers(ctx, dbgen.ListUsersParams{
		Column1: q, Username: like, FullName: like,
		Limit: int32(size), Offset: int32((page - 1) * size),
	})
	if err != nil {
		return ListResult{}, err
	}
	items := make([]UserResponse, 0, len(rows))
	deptNames := map[string]string{}
	for _, u := range rows {
		res := toResponse(u)
		if u.DepartmentID.Valid {
			id := u.DepartmentID.String
			name, ok := deptNames[id]
			if !ok {
				if d, err := s.q.GetDepartmentByID(ctx, id); err == nil {
					name = d.Name
				}
				deptNames[id] = name
			}
			res.DepartmentName = name
		}
		items = append(items, res)
	}
	return ListResult{Items: items, Page: page, Size: size, Total: total}, nil
}

func (s *Service) Lock(ctx context.Context, id string, locked bool) error {
	if _, err := s.q.GetUserByID(ctx, id); err != nil {
		return httpkit.ErrUserNotFound
	}
	if locked {
		if err := s.q.LockUser(ctx, id); err != nil {
			return err
		}
		s.record(ctx, "account.lock", id, nil)
		return nil
	}
	if err := s.q.UnlockUser(ctx, id); err != nil {
		return err
	}
	s.record(ctx, "account.unlock", id, nil)
	return nil
}

func (s *Service) ResetPassword(ctx context.Context, id, newPassword string) error {
	if len(newPassword) < 8 {
		return httpkit.New(422, "PASSWORD_TOO_SHORT", "password must be at least 8 characters")
	}
	if _, err := s.q.GetUserByID(ctx, id); err != nil {
		return httpkit.ErrUserNotFound
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), 10)
	if err != nil {
		return err
	}
	if err := s.q.UpdateUserPassword(ctx, dbgen.UpdateUserPasswordParams{
		ID: id, PasswordHash: string(hash),
	}); err != nil {
		return err
	}
	s.record(ctx, "account.reset_password", id, nil)
	return nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	if _, err := s.q.GetUserByID(ctx, id); err != nil {
		return httpkit.ErrUserNotFound
	}
	if err := s.q.DeleteUser(ctx, id); err != nil {
		return err
	}
	s.record(ctx, "account.delete", id, nil)
	return nil
}

func (s *Service) record(ctx context.Context, action, entityID string, detail any) {
	if s.rec == nil {
		return
	}
	actor := ""
	if c := httpkit.ClaimsFrom(ctx); c != nil {
		actor = c.UserID
	}
	s.rec.Record(audit.Entry{
		ActorID: actor, Action: action,
		Entity: "account", EntityID: entityID, Detail: detail,
	})
}
