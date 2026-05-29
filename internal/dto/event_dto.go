package dto

import (
	"time"

	"github.com/google/uuid"

	"github.com/marciocar/agenda/internal/domain"
)

// CreateEventRequest é o corpo aceito em POST /api/v1/events.
type CreateEventRequest struct {
	Title       string    `json:"title" binding:"required,min=1,max=255"`
	Description *string   `json:"description" binding:"omitempty,max=5000"`
	Location    *string   `json:"location" binding:"omitempty,max=255"`
	StartsAt    time.Time `json:"starts_at" binding:"required"`
	EndsAt      time.Time `json:"ends_at" binding:"required"`
}

// UpdateEventRequest é o corpo aceito em PATCH /api/v1/events/:id.
// Todos os campos são opcionais (atualização parcial); ponteiros distinguem
// "não enviado" de "enviado vazio".
type UpdateEventRequest struct {
	Title       *string    `json:"title" binding:"omitempty,min=1,max=255"`
	Description *string    `json:"description" binding:"omitempty,max=5000"`
	Location    *string    `json:"location" binding:"omitempty,max=255"`
	StartsAt    *time.Time `json:"starts_at"`
	EndsAt      *time.Time `json:"ends_at"`
}

// EventResponse é a representação serializada de um evento.
type EventResponse struct {
	ID           uuid.UUID         `json:"id"`
	Title        string            `json:"title"`
	Description  *string           `json:"description,omitempty"`
	Location     *string           `json:"location,omitempty"`
	StartsAt     time.Time         `json:"starts_at"`
	EndsAt       time.Time         `json:"ends_at"`
	ShareEnabled bool              `json:"share_enabled"`
	ShareToken   *string           `json:"share_token,omitempty"`
	CreatedAt    time.Time         `json:"created_at"`
	UpdatedAt    time.Time         `json:"updated_at"`
	Sessions     []SessionResponse `json:"sessions,omitempty"`
}

// SessionResponse é a representação serializada de uma sessão.
// Definido aqui para permitir o aninhamento em EventResponse; a Fase 3
// (SACOLA-42) reutiliza este tipo nos endpoints dedicados de sessão.
type SessionResponse struct {
	ID          uuid.UUID `json:"id"`
	EventID     uuid.UUID `json:"event_id"`
	Title       string    `json:"title"`
	Description *string   `json:"description,omitempty"`
	Speaker     *string   `json:"speaker,omitempty"`
	StartsAt    time.Time `json:"starts_at"`
	EndsAt      time.Time `json:"ends_at"`
	Capacity    *int      `json:"capacity,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// NewEventResponse converte uma entidade de domínio em EventResponse.
func NewEventResponse(e domain.Event, sessions []domain.Session) EventResponse {
	resp := EventResponse{
		ID:           e.ID,
		Title:        e.Title,
		Description:  e.Description,
		Location:     e.Location,
		StartsAt:     e.StartsAt,
		EndsAt:       e.EndsAt,
		ShareEnabled: e.ShareEnabled,
		ShareToken:   e.ShareToken,
		CreatedAt:    e.CreatedAt,
		UpdatedAt:    e.UpdatedAt,
	}
	for _, s := range sessions {
		resp.Sessions = append(resp.Sessions, NewSessionResponse(s))
	}
	return resp
}

// NewSessionResponse converte uma sessão de domínio em SessionResponse.
func NewSessionResponse(s domain.Session) SessionResponse {
	return SessionResponse{
		ID:          s.ID,
		EventID:     s.EventID,
		Title:       s.Title,
		Description: s.Description,
		Speaker:     s.Speaker,
		StartsAt:    s.StartsAt,
		EndsAt:      s.EndsAt,
		Capacity:    s.Capacity,
		CreatedAt:   s.CreatedAt,
		UpdatedAt:   s.UpdatedAt,
	}
}
