package domain

import (
	"time"

	"github.com/google/uuid"
)

// Session representa uma sessão dentro de um evento.
// Cada sessão tem sua própria janela de horário e capacidade opcional.
type Session struct {
	ID          uuid.UUID
	EventID     uuid.UUID
	Title       string
	Description *string
	Speaker     *string
	StartsAt    time.Time
	EndsAt      time.Time
	Capacity    *int
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
