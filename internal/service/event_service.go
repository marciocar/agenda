package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/marciocar/agenda/internal/domain"
	"github.com/marciocar/agenda/internal/dto"
	"github.com/marciocar/agenda/internal/repository"
)

// EventRepository define o contrato de persistência que EventService precisa.
// Permite substituição por mock em testes unitários sem dependência de banco.
type EventRepository interface {
	Create(ctx context.Context, e *domain.Event) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Event, error)
	List(ctx context.Context, limit, offset int) ([]domain.Event, error)
	ListSessionsByEvent(ctx context.Context, eventID uuid.UUID) ([]domain.Session, error)
	Update(ctx context.Context, id uuid.UUID, fields repository.EventUpdateFields) (*domain.Event, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

// EventService concentra as regras de negócio de eventos.
type EventService struct {
	repo EventRepository
}

// NewEventService cria o serviço com o repositório injetado via interface.
func NewEventService(repo EventRepository) *EventService {
	return &EventService{repo: repo}
}

// Create valida e persiste um novo evento.
func (s *EventService) Create(ctx context.Context, req dto.CreateEventRequest, createdBy *uuid.UUID) (dto.EventResponse, error) {
	if err := validatePeriod(req.StartsAt, req.EndsAt); err != nil {
		return dto.EventResponse{}, err
	}

	event := &domain.Event{
		Title:       req.Title,
		Description: req.Description,
		Location:    req.Location,
		StartsAt:    req.StartsAt,
		EndsAt:      req.EndsAt,
		CreatedBy:   createdBy,
	}

	if err := s.repo.Create(ctx, event); err != nil {
		return dto.EventResponse{}, err
	}
	return dto.NewEventResponse(*event, nil), nil
}

// GetByID retorna um evento com suas sessões aninhadas.
func (s *EventService) GetByID(ctx context.Context, id uuid.UUID) (dto.EventResponse, error) {
	event, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return dto.EventResponse{}, err
	}

	sessions, err := s.repo.ListSessionsByEvent(ctx, id)
	if err != nil {
		return dto.EventResponse{}, err
	}
	return dto.NewEventResponse(*event, sessions), nil
}

// List retorna eventos paginados com limites defensivos aplicados.
func (s *EventService) List(ctx context.Context, limit, offset int) ([]dto.EventResponse, error) {
	limit, offset = sanitizePagination(limit, offset)

	events, err := s.repo.List(ctx, limit, offset)
	if err != nil {
		return nil, err
	}

	resp := make([]dto.EventResponse, 0, len(events))
	for _, e := range events {
		resp = append(resp, dto.NewEventResponse(e, nil))
	}
	return resp, nil
}

// Update valida e aplica atualização parcial.
func (s *EventService) Update(ctx context.Context, id uuid.UUID, req dto.UpdateEventRequest) (dto.EventResponse, error) {
	current, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return dto.EventResponse{}, err
	}

	starts := current.StartsAt
	if req.StartsAt != nil {
		starts = *req.StartsAt
	}
	ends := current.EndsAt
	if req.EndsAt != nil {
		ends = *req.EndsAt
	}
	if err := validatePeriod(starts, ends); err != nil {
		return dto.EventResponse{}, err
	}

	updated, err := s.repo.Update(ctx, id, repository.EventUpdateFields{
		Title:       req.Title,
		Description: req.Description,
		Location:    req.Location,
		StartsAt:    req.StartsAt,
		EndsAt:      req.EndsAt,
	})
	if err != nil {
		return dto.EventResponse{}, err
	}

	sessions, err := s.repo.ListSessionsByEvent(ctx, id)
	if err != nil {
		return dto.EventResponse{}, err
	}
	return dto.NewEventResponse(*updated, sessions), nil
}

// Delete remove um evento e suas entidades dependentes via CASCADE.
func (s *EventService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}

// validatePeriod verifica que ends é posterior a starts.
// Função exportável para facilitar testes de regra de domínio.
func validatePeriod(starts, ends time.Time) error {
	if !ends.After(starts) {
		return fmt.Errorf("%w: ends_at deve ser posterior a starts_at", domain.ErrValidation)
	}
	return nil
}

// sanitizePagination aplica limites defensivos sobre limit e offset.
// Máximo de 100 por página; default de 20 quando <= 0.
func sanitizePagination(limit, offset int) (int, int) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}
