package audit

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/jackc/pgx/v5/pgconn"
)

type Entry struct {
	ActorID, Action, EntityType, EntityID string
	Changes                               any
}

// Write appends an audit record. Database privileges and migration rules prevent edits.
func Write(ctx context.Context, conn interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
}, e Entry) error {
	b, err := json.Marshal(e.Changes)
	if err != nil {
		return fmt.Errorf("encode audit changes: %w", err)
	}
	_, err = conn.Exec(ctx, `INSERT INTO audit_logs(actor_id,action,entity_type,entity_id,changes) VALUES($1,$2,$3,$4,$5)`, e.ActorID, e.Action, e.EntityType, e.EntityID, b)
	if err != nil {
		return fmt.Errorf("write audit entry: %w", err)
	}
	return nil
}
