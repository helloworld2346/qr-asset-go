package audit

import (
	"context"
	"encoding/json"

	dbgen "github.com/helloworld2346/qr-asset-go/internal/platform/db/gen"
)

type Service struct{ q dbgen.Querier }

func NewService(q dbgen.Querier) *Service { return &Service{q: q} }

type AuditResponse struct {
	ID        string           `json:"id"`
	ActorID   string           `json:"actor_id"`
	Action    string           `json:"action"`
	Entity    string           `json:"entity"`
	EntityID  string           `json:"entity_id"`
	Detail    *json.RawMessage `json:"detail,omitempty"`
	CreatedAt string           `json:"created_at"`
}

type ListResult struct {
	Items []AuditResponse `json:"items"`
	Page  int             `json:"page"`
	Size  int             `json:"size"`
	Total int64           `json:"total"`
}

func (s *Service) List(ctx context.Context, page, size int, actorID, entity, action string) (ListResult, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 200 {
		size = 20
	}
	total, err := s.q.CountAuditLogs(ctx, dbgen.CountAuditLogsParams{
		Column1: actorID, ActorID: actorID,
		Column3: entity, Entity: entity,
		Column5: action, Action: action,
	})
	if err != nil {
		return ListResult{}, err
	}
	rows, err := s.q.ListAuditLogs(ctx, dbgen.ListAuditLogsParams{
		Column1: actorID, ActorID: actorID,
		Column3: entity, Entity: entity,
		Column5: action, Action: action,
		Limit: int32(size), Offset: int32((page - 1) * size),
	})
	if err != nil {
		return ListResult{}, err
	}
	items := make([]AuditResponse, 0, len(rows))
	for _, a := range rows {
		items = append(items, AuditResponse{
			ID: a.ID, ActorID: a.ActorID, Action: a.Action,
			Entity: a.Entity, EntityID: a.EntityID, Detail: a.Detail,
			CreatedAt: a.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		})
	}
	return ListResult{Items: items, Page: page, Size: size, Total: total}, nil
}
