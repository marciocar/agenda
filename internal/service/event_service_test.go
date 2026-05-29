package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/marciocar/agenda/internal/domain"
	"github.com/marciocar/agenda/internal/dto"
	"github.com/marciocar/agenda/internal/repository"
	"github.com/marciocar/agenda/internal/service"
)

// --- Mock do repositório ---

type mockEventRepo struct {
	createFn             func(ctx context.Context, e *domain.Event) error
	getByIDFn            func(ctx context.Context, id uuid.UUID) (*domain.Event, error)
	listFn               func(ctx context.Context, limit, offset int) ([]domain.Event, error)
	listSessionsByEventFn func(ctx context.Context, eventID uuid.UUID) ([]domain.Session, error)
	updateFn             func(ctx context.Context, id uuid.UUID, fields repository.EventUpdateFields) (*domain.Event, error)
	deleteFn             func(ctx context.Context, id uuid.UUID) error
}

func (m *mockEventRepo) Create(ctx context.Context, e *domain.Event) error {
	if m.createFn != nil {
		return m.createFn(ctx, e)
	}
	e.ID = uuid.New()
	e.CreatedAt = time.Now()
	e.UpdatedAt = e.CreatedAt
	return nil
}
func (m *mockEventRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Event, error) {
	if m.getByIDFn != nil {
		return m.getByIDFn(ctx, id)
	}
	return nil, domain.ErrNotFound
}
func (m *mockEventRepo) List(ctx context.Context, limit, offset int) ([]domain.Event, error) {
	if m.listFn != nil {
		return m.listFn(ctx, limit, offset)
	}
	return nil, nil
}
func (m *mockEventRepo) ListSessionsByEvent(ctx context.Context, eventID uuid.UUID) ([]domain.Session, error) {
	if m.listSessionsByEventFn != nil {
		return m.listSessionsByEventFn(ctx, eventID)
	}
	return nil, nil
}
func (m *mockEventRepo) Update(ctx context.Context, id uuid.UUID, fields repository.EventUpdateFields) (*domain.Event, error) {
	if m.updateFn != nil {
		return m.updateFn(ctx, id, fields)
	}
	return nil, nil
}
func (m *mockEventRepo) Delete(ctx context.Context, id uuid.UUID) error {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, id)
	}
	return nil
}

// --- Caso 1: Validação de período (BLOCKER) ---

func TestEventService_Create_ValidatePeriod(t *testing.T) {
	now := time.Now()
	svc := service.NewEventService(&mockEventRepo{})

	cases := []struct {
		name    string
		starts  time.Time
		ends    time.Time
		wantErr bool
	}{
		{
			name:    "ends igual a starts deve falhar",
			starts:  now.Add(1 * time.Hour),
			ends:    now.Add(1 * time.Hour),
			wantErr: true,
		},
		{
			name:    "ends antes de starts deve falhar",
			starts:  now.Add(2 * time.Hour),
			ends:    now.Add(1 * time.Hour),
			wantErr: true,
		},
		{
			name:    "período futuro válido deve passar",
			starts:  now.Add(1 * time.Hour),
			ends:    now.Add(3 * time.Hour),
			wantErr: false,
		},
		{
			name:    "período no passado é aceito (o sistema não bloqueia eventos retrospectivos)",
			starts:  now.Add(-2 * time.Hour),
			ends:    now.Add(-1 * time.Hour),
			wantErr: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.Create(context.Background(), dto.CreateEventRequest{
				Title:    "Evento Teste",
				StartsAt: tc.starts,
				EndsAt:   tc.ends,
			}, nil)

			if tc.wantErr && err == nil {
				t.Fatal("esperava erro de validação, não recebeu nenhum")
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("não esperava erro, recebeu: %v", err)
			}
		})
	}
}

func TestEventService_Update_ValidatePeriod(t *testing.T) {
	now := time.Now()
	fixed := now.Add(5 * time.Hour)

	existingEvent := &domain.Event{
		ID:       uuid.New(),
		Title:    "Original",
		StartsAt: now.Add(1 * time.Hour),
		EndsAt:   now.Add(3 * time.Hour),
	}

	repo := &mockEventRepo{
		getByIDFn: func(_ context.Context, _ uuid.UUID) (*domain.Event, error) {
			return existingEvent, nil
		},
	}
	svc := service.NewEventService(repo)

	t.Run("alterar ends para antes do starts atual deve falhar", func(t *testing.T) {
		before := existingEvent.StartsAt.Add(-1 * time.Hour)
		_, err := svc.Update(context.Background(), existingEvent.ID, dto.UpdateEventRequest{
			EndsAt: &before,
		})
		if err == nil {
			t.Fatal("esperava erro de validação ao setar ends anterior a starts, não recebeu")
		}
	})

	t.Run("atualizar apenas location (sem afetar período) deve passar", func(t *testing.T) {
		loc := "Sala 2"
		repo.updateFn = func(_ context.Context, _ uuid.UUID, _ repository.EventUpdateFields) (*domain.Event, error) {
			e := *existingEvent
			e.Location = &loc
			return &e, nil
		}
		_, err := svc.Update(context.Background(), existingEvent.ID, dto.UpdateEventRequest{
			Location: &loc,
		})
		if err != nil {
			t.Fatalf("não esperava erro ao atualizar location: %v", err)
		}
	})

	t.Run("ends futuro válido deve passar", func(t *testing.T) {
		repo.updateFn = func(_ context.Context, _ uuid.UUID, _ repository.EventUpdateFields) (*domain.Event, error) {
			e := *existingEvent
			e.EndsAt = fixed
			return &e, nil
		}
		_, err := svc.Update(context.Background(), existingEvent.ID, dto.UpdateEventRequest{
			EndsAt: &fixed,
		})
		if err != nil {
			t.Fatalf("não esperava erro: %v", err)
		}
	})
}

// --- Caso 2: Paginação — limites e offsets inválidos (BLOCKER) ---

func TestEventService_List_PaginationDefaults(t *testing.T) {
	var capturedLimit, capturedOffset int

	repo := &mockEventRepo{
		listFn: func(_ context.Context, limit, offset int) ([]domain.Event, error) {
			capturedLimit = limit
			capturedOffset = offset
			return nil, nil
		},
	}
	svc := service.NewEventService(repo)

	cases := []struct {
		name           string
		inputLimit     int
		inputOffset    int
		expectedLimit  int
		expectedOffset int
	}{
		{"limit zero → default 20", 0, 0, 20, 0},
		{"limit negativo → default 20", -10, 0, 20, 0},
		{"limit acima de 100 → 20 (default)", 500, 0, 20, 0},
		{"offset negativo → zero", 10, -5, 10, 0},
		{"valores válidos passam inalterados", 50, 10, 50, 10},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, _ = svc.List(context.Background(), tc.inputLimit, tc.inputOffset)

			if capturedLimit != tc.expectedLimit {
				t.Errorf("limit enviado ao repo: esperado %d, recebeu %d",
					tc.expectedLimit, capturedLimit)
			}
			if capturedOffset != tc.expectedOffset {
				t.Errorf("offset enviado ao repo: esperado %d, recebeu %d",
					tc.expectedOffset, capturedOffset)
			}
		})
	}
}
