package domain

import (
	"time"

	"github.com/google/uuid"
)

// Participant representa um membro interno da equipe MagenPay que interage
// com a agenda (RSVP e comentários). InternalUserID referencia o usuário
// interno da plataforma quando disponível.
type Participant struct {
	ID             uuid.UUID
	InternalUserID *uuid.UUID
	Name           string
	Email          string
	CreatedAt      time.Time
}

// RSVPStatus enumera os estados possíveis de confirmação de presença.
type RSVPStatus string

const (
	RSVPGoing    RSVPStatus = "going"
	RSVPMaybe    RSVPStatus = "maybe"
	RSVPDeclined RSVPStatus = "declined"
)

// Valid informa se o status de RSVP é um dos valores aceitos.
func (s RSVPStatus) Valid() bool {
	switch s {
	case RSVPGoing, RSVPMaybe, RSVPDeclined:
		return true
	default:
		return false
	}
}

// RSVP representa a confirmação de presença de um participante numa sessão.
// Endpoints ficam em SACOLA-38; aqui o tipo existe para o schema coeso.
type RSVP struct {
	ID            uuid.UUID
	SessionID     uuid.UUID
	ParticipantID uuid.UUID
	Status        RSVPStatus
	RespondedAt   time.Time
}

// Comment representa um comentário de um participante numa sessão.
// Endpoints ficam em SACOLA-39.
type Comment struct {
	ID            uuid.UUID
	SessionID     uuid.UUID
	ParticipantID uuid.UUID
	Body          string
	CreatedAt     time.Time
}
