package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/marciocar/agenda/internal/domain"
)

// EventRepository encapsula o acesso aos dados de eventos (e leitura aninhada
// das sessões para a visão de detalhe).
type EventRepository struct {
	pool *pgxpool.Pool
}

// NewEventRepository cria o repositório com o pool de conexões injetado.
func NewEventRepository(pool *pgxpool.Pool) *EventRepository {
	return &EventRepository{pool: pool}
}

// Create insere um novo evento e devolve a entidade com os campos gerados
// pelo banco (id, created_at, updated_at).
func (r *EventRepository) Create(ctx context.Context, e *domain.Event) error {
	const q = `
		INSERT INTO events (title, description, location, starts_at, ends_at, created_by)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, share_enabled, created_at, updated_at`

	row := r.pool.QueryRow(ctx, q, e.Title, e.Description, e.Location, e.StartsAt, e.EndsAt, e.CreatedBy)
	if err := row.Scan(&e.ID, &e.ShareEnabled, &e.CreatedAt, &e.UpdatedAt); err != nil {
		return fmt.Errorf("inserir evento: %w", err)
	}
	return nil
}

// GetByID busca um evento pelo ID. Retorna domain.ErrNotFound se inexistente.
func (r *EventRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Event, error) {
	const q = `
		SELECT id, title, description, location, starts_at, ends_at,
		       share_token, share_enabled, created_by, created_at, updated_at
		FROM events
		WHERE id = $1`

	var e domain.Event
	row := r.pool.QueryRow(ctx, q, id)
	err := row.Scan(
		&e.ID, &e.Title, &e.Description, &e.Location, &e.StartsAt, &e.EndsAt,
		&e.ShareToken, &e.ShareEnabled, &e.CreatedBy, &e.CreatedAt, &e.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("buscar evento: %w", err)
	}
	return &e, nil
}

// List devolve eventos paginados, ordenados pela data de início (mais próximos primeiro).
func (r *EventRepository) List(ctx context.Context, limit, offset int) ([]domain.Event, error) {
	const q = `
		SELECT id, title, description, location, starts_at, ends_at,
		       share_token, share_enabled, created_by, created_at, updated_at
		FROM events
		ORDER BY starts_at ASC
		LIMIT $1 OFFSET $2`

	rows, err := r.pool.Query(ctx, q, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("listar eventos: %w", err)
	}
	defer rows.Close()

	var events []domain.Event
	for rows.Next() {
		var e domain.Event
		if err := rows.Scan(
			&e.ID, &e.Title, &e.Description, &e.Location, &e.StartsAt, &e.EndsAt,
			&e.ShareToken, &e.ShareEnabled, &e.CreatedBy, &e.CreatedAt, &e.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan de evento: %w", err)
		}
		events = append(events, e)
	}
	return events, rows.Err()
}

// ListSessionsByEvent carrega as sessões de um evento para a visão de detalhe.
// A escrita de sessões fica na Fase 3 (SACOLA-42); aqui é leitura para aninhamento.
func (r *EventRepository) ListSessionsByEvent(ctx context.Context, eventID uuid.UUID) ([]domain.Session, error) {
	const q = `
		SELECT id, event_id, title, description, speaker, starts_at, ends_at,
		       capacity, created_at, updated_at
		FROM sessions
		WHERE event_id = $1
		ORDER BY starts_at ASC`

	rows, err := r.pool.Query(ctx, q, eventID)
	if err != nil {
		return nil, fmt.Errorf("listar sessões do evento: %w", err)
	}
	defer rows.Close()

	var sessions []domain.Session
	for rows.Next() {
		var s domain.Session
		if err := rows.Scan(
			&s.ID, &s.EventID, &s.Title, &s.Description, &s.Speaker,
			&s.StartsAt, &s.EndsAt, &s.Capacity, &s.CreatedAt, &s.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan de sessão: %w", err)
		}
		sessions = append(sessions, s)
	}
	return sessions, rows.Err()
}

// Update aplica atualização parcial. Apenas os campos não-nulos em `fields`
// são alterados. Retorna domain.ErrNotFound se o evento não existir.
func (r *EventRepository) Update(ctx context.Context, id uuid.UUID, fields EventUpdateFields) (*domain.Event, error) {
	set := make([]string, 0, 5)
	args := make([]any, 0, 6)
	i := 1

	if fields.Title != nil {
		set = append(set, fmt.Sprintf("title = $%d", i))
		args = append(args, *fields.Title)
		i++
	}
	if fields.Description != nil {
		set = append(set, fmt.Sprintf("description = $%d", i))
		args = append(args, *fields.Description)
		i++
	}
	if fields.Location != nil {
		set = append(set, fmt.Sprintf("location = $%d", i))
		args = append(args, *fields.Location)
		i++
	}
	if fields.StartsAt != nil {
		set = append(set, fmt.Sprintf("starts_at = $%d", i))
		args = append(args, *fields.StartsAt)
		i++
	}
	if fields.EndsAt != nil {
		set = append(set, fmt.Sprintf("ends_at = $%d", i))
		args = append(args, *fields.EndsAt)
		i++
	}

	// Nada para atualizar além do timestamp: apenas retorna o estado atual.
	if len(set) == 0 {
		return r.GetByID(ctx, id)
	}

	set = append(set, "updated_at = now()")
	args = append(args, id)

	q := fmt.Sprintf(`
		UPDATE events SET %s
		WHERE id = $%d
		RETURNING id, title, description, location, starts_at, ends_at,
		          share_token, share_enabled, created_by, created_at, updated_at`,
		strings.Join(set, ", "), i)

	var e domain.Event
	row := r.pool.QueryRow(ctx, q, args...)
	err := row.Scan(
		&e.ID, &e.Title, &e.Description, &e.Location, &e.StartsAt, &e.EndsAt,
		&e.ShareToken, &e.ShareEnabled, &e.CreatedBy, &e.CreatedAt, &e.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("atualizar evento: %w", err)
	}
	return &e, nil
}

// Delete remove um evento (sessões/rsvps/comments caem por CASCADE).
// Retorna domain.ErrNotFound se nada foi removido.
func (r *EventRepository) Delete(ctx context.Context, id uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM events WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("remover evento: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// EventUpdateFields carrega os campos opcionais de uma atualização parcial.
type EventUpdateFields struct {
	Title       *string
	Description *string
	Location    *string
	StartsAt    *time.Time
	EndsAt      *time.Time
}
