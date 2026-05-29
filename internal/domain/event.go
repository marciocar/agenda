package domain

import (
	"time"

	"github.com/google/uuid"
)

// Event representa um evento da Agenda Interativa.
// Um evento agrupa sessões e pode ser compartilhado publicamente via ShareToken.
type Event struct {
	ID           uuid.UUID
	Title        string
	Description  *string
	Location     *string
	StartsAt     time.Time
	EndsAt       time.Time
	ShareToken   *string
	ShareEnabled bool
	CreatedBy    *uuid.UUID
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
