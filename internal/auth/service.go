package auth

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/helloworld2346/qr-asset-go/internal/platform/db/gen"
	"github.com/helloworld2346/qr-asset-go/internal/platform/httpkit"
	"github.com/helloworld2346/qr-asset-go/internal/audit"
)

type Service struct {  
	q      dbgen.Querier  
	issuer *httpkit.JWTIssuer  
	rec    *audit.Recorder  
}  
  
func NewService(q dbgen.Querier, issuer *httpkit.JWTIssuer, rec *audit.Recorder) *Service {  
	return &Service{q: q, issuer: issuer, rec: rec}  
}  

type LoginInput struct {
	Username string `json:"username" validate:"required"`
	Password string `json:"password" validate:"required"`
}

type RefreshInput struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

type TokenInput struct {
	Token string `json:"token" validate:"required"`
}

type IntrospectResult struct {
	Active bool `json:"active"`
}

type ChangePasswordInput struct {
	OldPassword string `json:"old_password" validate:"required"`
	NewPassword string `json:"new_password" validate:"required,min=8"`
}

func (s *Service) recordLoginFail(username, reason string) {  
	if s.rec == nil {  
		return  
	}  
	s.rec.Record(audit.Entry{  
		ActorID: "", Action: "auth.login_failed",  
		Entity: "auth", EntityID: username,  
		Detail: map[string]any{"username": username, "reason": reason},  
	})  
}

func (s *Service) Login(ctx context.Context, in LoginInput) (httpkit.TokenPair, error) {  
	user, err := s.q.GetUserByUsername(ctx, in.Username)  
	if err != nil {  
		s.recordLoginFail(in.Username, "user_not_found")  
		return httpkit.TokenPair{}, httpkit.ErrInvalidCredentials  
	}  
	if user.IsLocked {  
		s.recordLoginFail(in.Username, "account_locked")  
		return httpkit.TokenPair{}, httpkit.ErrAccountLocked  
	}  
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(in.Password)) != nil {  
		s.recordLoginFail(in.Username, "wrong_password")  
		return httpkit.TokenPair{}, httpkit.ErrInvalidCredentials  
	}  
	return s.issuer.Issue(user.ID, string(user.Role), nullStr(user.DepartmentID))  
}

func (s *Service) Refresh(ctx context.Context, in RefreshInput) (httpkit.TokenPair, error) {
	claims, err := s.issuer.Parse(in.RefreshToken)
	if err != nil || claims.TokenType != "refresh" {
		return httpkit.TokenPair{}, httpkit.ErrTokenInvalid
	}
	if revoked, _ := s.q.IsTokenInvalidated(ctx, claims.ID); revoked {
		return httpkit.TokenPair{}, httpkit.ErrTokenInvalid
	}
	user, err := s.q.GetUserByID(ctx, claims.UserID)
	if err != nil {
		return httpkit.TokenPair{}, httpkit.ErrTokenInvalid
	}
	if user.IsLocked {
		return httpkit.TokenPair{}, httpkit.ErrAccountLocked
	}
	return s.issuer.Issue(user.ID, string(user.Role), nullStr(user.DepartmentID))
}

func (s *Service) Introspect(ctx context.Context, in TokenInput) IntrospectResult {
	claims, err := s.issuer.Parse(in.Token)
	if err != nil {
		return IntrospectResult{Active: false}
	}
	revoked, err := s.q.IsTokenInvalidated(ctx, claims.ID)
	return IntrospectResult{Active: err == nil && !revoked}
}

func (s *Service) Logout(ctx context.Context, in TokenInput) error {
	claims, err := s.issuer.Parse(in.Token)
	if err != nil {
		return httpkit.ErrTokenInvalid
	}
	exp := time.Now().Add(time.Hour)
	if claims.ExpiresAt != nil {
		exp = claims.ExpiresAt.Time
	}
	return s.q.InsertInvalidatedToken(ctx, dbgen.InsertInvalidatedTokenParams{
		Jti: claims.ID, ExpiresAt: exp,
	})
}

func (s *Service) ChangePassword(ctx context.Context, userID string, in ChangePasswordInput) error {
	user, err := s.q.GetUserByID(ctx, userID)
	if err != nil {
		return httpkit.ErrUserNotFound
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(in.OldPassword)) != nil {
		return httpkit.New(400, "WRONG_PASSWORD", "old password is incorrect")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.NewPassword), 10)
	if err != nil {
		return err
	}
	return s.q.UpdateUserPassword(ctx, dbgen.UpdateUserPasswordParams{
		ID: userID, PasswordHash: string(hash),
	})
}

func (s *Service) IsTokenInvalidated(ctx context.Context, jti string) (bool, error) {
	return s.q.IsTokenInvalidated(ctx, jti)
}

func IsNotFound(err error) bool { return errors.Is(err, sql.ErrNoRows) }

func nullStr(ns sql.NullString) string {
	if ns.Valid {
		return ns.String
	}
	return ""
}
