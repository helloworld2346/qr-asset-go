package audit

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	dbgen "github.com/helloworld2346/qr-asset-go/internal/platform/db/gen"
	"github.com/helloworld2346/qr-asset-go/internal/platform/httpkit"
)

type Entry struct {
	ActorID  string
	Action   string
	Entity   string
	EntityID string
	Detail   any
}

type Recorder struct {
	q   dbgen.Querier
	ch  chan Entry
	log *slog.Logger
}

func NewRecorder(q dbgen.Querier, log *slog.Logger) *Recorder {
	return &Recorder{q: q, ch: make(chan Entry, 256), log: log}
}

func (r *Recorder) Start(ctx context.Context) {
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case e := <-r.ch:
				r.write(e)
			}
		}
	}()
}

func (r *Recorder) Record(e Entry) {
	select {
	case r.ch <- e:
	default:
		r.log.Warn("audit buffer full, dropping entry", "action", e.Action, "entity", e.Entity)
	}
}

func (r *Recorder) write(e Entry) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var detail *json.RawMessage
	if e.Detail != nil {
		if b, err := json.Marshal(e.Detail); err == nil {
			raw := json.RawMessage(b)
			detail = &raw
		}
	}
	err := r.q.CreateAuditLog(ctx, dbgen.CreateAuditLogParams{
		ID:       httpkit.NewULID(),
		ActorID:  e.ActorID,
		Action:   e.Action,
		Entity:   e.Entity,
		EntityID: e.EntityID,
		Detail:   detail,
	})
	if err != nil {
		r.log.Error("audit write failed", "err", err, "action", e.Action)
	}
}
