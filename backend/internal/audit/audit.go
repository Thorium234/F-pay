// Package audit writes append-only business audit events.
package audit

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

// Execer is satisfied by both *pgxpool.Pool and pgx.Tx so audit rows can be
// written in the same transaction as the business change.
type Execer interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
}

// Entry describes one audit event.
type Entry struct {
	CompanyID  *string
	ActorID    *string
	Action     string
	EntityType string
	EntityID   *string
	Previous   any
	Next       any
	Reason     string
	RequestID  string
}

// Record inserts an audit event using the given executor.
func Record(ctx context.Context, q Execer, e Entry) error {
	var prev, next []byte
	var err error
	if e.Previous != nil {
		prev, err = json.Marshal(e.Previous)
		if err != nil {
			return fmt.Errorf("marshal previous audit values: %w", err)
		}
	}
	if e.Next != nil {
		next, err = json.Marshal(e.Next)
		if err != nil {
			return fmt.Errorf("marshal new audit values: %w", err)
		}
	}
	var entityID *uuid.UUID
	if e.EntityID != nil && *e.EntityID != "" {
		parsed, err := uuid.Parse(*e.EntityID)
		if err != nil {
			return fmt.Errorf("parse audit entity id: %w", err)
		}
		entityID = &parsed
	}
	var reason *string
	if e.Reason != "" {
		reason = &e.Reason
	}
	var requestID *string
	if e.RequestID != "" {
		requestID = &e.RequestID
	}
	_, err = q.Exec(ctx, `
		INSERT INTO audit_logs (company_id, actor_id, action, entity_type, entity_id, previous_values, new_values, reason, request_id, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
		e.CompanyID, e.ActorID, e.Action, e.EntityType, entityID, jsonOrNil(prev), jsonOrNil(next), reason, requestID, time.Now().UTC(),
	)
	if err != nil {
		return fmt.Errorf("insert audit log: %w", err)
	}
	return nil
}

func jsonOrNil(b []byte) any {
	if len(b) == 0 {
		return nil
	}
	return string(b)
}
