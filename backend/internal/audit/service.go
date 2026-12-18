package audit

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Event struct {
	CompanyID  *uuid.UUID
	ActorID    *uuid.UUID
	ActorRole  string
	Action     string
	EntityType string
	EntityID   *uuid.UUID
	RequestID  string
	IPAddress  string
	Before     interface{}
	After      interface{}
	Metadata   map[string]interface{}
}

func Record(ctx context.Context, pool *pgxpool.Pool, e Event) error {
	var beforeB, afterB, metaB []byte
	var err error
	if e.Before != nil {
		beforeB, err = json.Marshal(e.Before)
		if err != nil {
			return err
		}
	}
	if e.After != nil {
		afterB, err = json.Marshal(e.After)
		if err != nil {
			return err
		}
	}
	if e.Metadata != nil {
		metaB, err = json.Marshal(e.Metadata)
		if err != nil {
			return err
		}
	}
	_, err = pool.Exec(ctx, `
		INSERT INTO audit_events (company_id, actor_user_id, actor_role, action, entity_type, entity_id, request_id, ip_address, before_state, after_state, metadata)
		VALUES ($1,$2,$3,$4,$5,$6,NULLIF($7,''),NULLIF($8,''),$9,$10,$11)
	`, e.CompanyID, e.ActorID, nullStr(e.ActorRole), e.Action, e.EntityType, e.EntityID, e.RequestID, e.IPAddress, nullJSON(beforeB), nullJSON(afterB), nullJSON(metaB))
	return err
}

func nullStr(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}
func nullJSON(b []byte) interface{} {
	if len(b) == 0 {
		return nil
	}
	return b
}
