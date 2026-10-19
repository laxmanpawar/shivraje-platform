package models

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ctxKey string

// ActorContextKey holds the acting user ID for GORM audit callbacks.
const ActorContextKey ctxKey = "audit_actor"

// Base is embedded by every persisted entity: UUID primary key plus audit columns.
type Base struct {
	ID        uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	CreatedAt time.Time  `json:"createdAt"`
	UpdatedAt time.Time  `json:"updatedAt"`
	CreatedBy *uuid.UUID `gorm:"type:uuid;index" json:"createdBy,omitempty"`
	UpdatedBy *uuid.UUID `gorm:"type:uuid;index" json:"updatedBy,omitempty"`
}

func (b *Base) BeforeCreate(tx *gorm.DB) error {
	if b.ID == uuid.Nil {
		b.ID = uuid.New()
	}
	if actor := ActorFrom(tx.Statement.Context); actor != nil {
		if b.CreatedBy == nil {
			b.CreatedBy = actor
		}
		if b.UpdatedBy == nil {
			b.UpdatedBy = actor
		}
	}
	return nil
}

func (b *Base) BeforeUpdate(tx *gorm.DB) error {
	if actor := ActorFrom(tx.Statement.Context); actor != nil {
		b.UpdatedBy = actor
	}
	return nil
}

func ActorFrom(ctx context.Context) *uuid.UUID {
	if ctx == nil {
		return nil
	}
	v := ctx.Value(ActorContextKey)
	id, ok := v.(uuid.UUID)
	if !ok || id == uuid.Nil {
		return nil
	}
	copyID := id
	return &copyID
}

func WithActor(ctx context.Context, userID uuid.UUID) context.Context {
	return context.WithValue(ctx, ActorContextKey, userID)
}
