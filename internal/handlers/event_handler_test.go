package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/marciocar/agenda/internal/domain"
	"github.com/marciocar/agenda/internal/dto"
	"github.com/marciocar/agenda/internal/handlers"
)

// --- Mock do serviço ---

type mockEventService struct {
	createFn  func(ctx context.Context, req dto.CreateEventRequest, uid *uuid.UUID) (dto.EventResponse, error)
	getByIDFn func(ctx context.Context, id uuid.UUID) (dto.EventResponse, error)
	listFn    func(ctx context.Context, limit, offset int) ([]dto.EventResponse, error)
	updateFn  func(ctx context.Context, id uuid.UUID, req dto.UpdateEventRequest) (dto.EventResponse, error)
	deleteFn  func(ctx context.Context, id uuid.UUID) error
}

func (m *mockEventService) Create(ctx context.Context, req dto.CreateEventRequest, uid *uuid.UUID) (dto.EventResponse, error) {
	if m.createFn != nil {
		return m.createFn(ctx, req, uid)
	}
	return dto.EventResponse{ID: uuid.New(), Title: req.Title}, nil
}
func (m *mockEventService) GetByID(ctx context.Context, id uuid.UUID) (dto.EventResponse, error) {
	if m.getByIDFn != nil {
		return m.getByIDFn(ctx, id)
	}
	return dto.EventResponse{}, domain.ErrNotFound
}
func (m *mockEventService) List(ctx context.Context, limit, offset int) ([]dto.EventResponse, error) {
	if m.listFn != nil {
		return m.listFn(ctx, limit, offset)
	}
	return nil, nil
}
func (m *mockEventService) Update(ctx context.Context, id uuid.UUID, req dto.UpdateEventRequest) (dto.EventResponse, error) {
	if m.updateFn != nil {
		return m.updateFn(ctx, id, req)
	}
	return dto.EventResponse{}, domain.ErrNotFound
}
func (m *mockEventService) Delete(ctx context.Context, id uuid.UUID) error {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, id)
	}
	return nil
}

// --- helpers ---

func setupTestRouter(svc handlers.EventServiceInterface) *gin.Engine {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(gin.Recovery())
	api := engine.Group("/api/v1")
	api.Use(handlers.InternalAuthMiddleware())
	handlers.NewEventHandler(svc).RegisterRoutes(api)
	return engine
}

const validUserID = "11111111-1111-1111-1111-111111111111"

func authHeader(req *http.Request) *http.Request {
	req.Header.Set("X-Internal-User", validUserID)
	req.Header.Set("Content-Type", "application/json")
	return req
}

// --- Testes de payload inválido (BLOCKER) ---

func TestEventHandler_Create_InvalidPayload(t *testing.T) {
	svc := &mockEventService{}
	r := setupTestRouter(svc)

	cases := []struct {
		name       string
		body       string
		wantStatus int
	}{
		{
			name:       "JSON malformado deve retornar 422",
			body:       `{title: sem aspas}`,
			wantStatus: http.StatusUnprocessableEntity,
		},
		{
			name:       "body vazio deve retornar 422",
			body:       `{}`,
			wantStatus: http.StatusUnprocessableEntity,
		},
		{
			name:       "title ausente deve retornar 422",
			body:       `{"starts_at":"2026-07-01T14:00:00Z","ends_at":"2026-07-01T16:00:00Z"}`,
			wantStatus: http.StatusUnprocessableEntity,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/events",
				bytes.NewBufferString(tc.body))
			req = authHeader(req)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != tc.wantStatus {
				t.Errorf("status: esperado %d, recebeu %d — body: %s",
					tc.wantStatus, w.Code, w.Body.String())
			}

			var resp map[string]any
			if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
				t.Fatalf("resposta não é JSON válido: %v — body: %s", err, w.Body.String())
			}
			if resp["error"] == nil {
				t.Error("campo 'error' ausente na resposta de erro")
			}
		})
	}
}

// --- Teste de auth (middleware) ---

func TestEventHandler_Auth_MissingOrInvalidHeader(t *testing.T) {
	svc := &mockEventService{}
	r := setupTestRouter(svc)

	t.Run("sem header X-Internal-User deve retornar 401", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/events", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusUnauthorized {
			t.Errorf("esperado 401, recebeu %d", w.Code)
		}
	})

	t.Run("header com UUID inválido deve retornar 401", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/events", nil)
		req.Header.Set("X-Internal-User", "nao-e-um-uuid")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusUnauthorized {
			t.Errorf("esperado 401, recebeu %d", w.Code)
		}
	})
}

// --- Teste de mapeamento 404 ---

func TestEventHandler_GetByID_NotFound(t *testing.T) {
	svc := &mockEventService{
		getByIDFn: func(_ context.Context, _ uuid.UUID) (dto.EventResponse, error) {
			return dto.EventResponse{}, domain.ErrNotFound
		},
	}
	r := setupTestRouter(svc)

	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/events/22222222-2222-2222-2222-222222222222", nil)
	req = authHeader(req)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("esperado 404, recebeu %d — body: %s", w.Code, w.Body.String())
	}

	var resp map[string]any
	json.Unmarshal(w.Body.Bytes(), &resp)
	errField, _ := resp["error"].(map[string]any)
	if errField["code"] != "not_found" {
		t.Errorf("code esperado 'not_found', recebeu: %v", errField["code"])
	}
}
