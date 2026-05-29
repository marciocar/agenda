package handlers

import (
	"context"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/marciocar/agenda/internal/dto"
)

// EventServiceInterface define o contrato que EventHandler precisa do serviço.
// Declarada aqui (no pacote consumidor) segundo a convenção Go "accept interfaces".
type EventServiceInterface interface {
	Create(ctx context.Context, req dto.CreateEventRequest, uid *uuid.UUID) (dto.EventResponse, error)
	GetByID(ctx context.Context, id uuid.UUID) (dto.EventResponse, error)
	List(ctx context.Context, limit, offset int) ([]dto.EventResponse, error)
	Update(ctx context.Context, id uuid.UUID, req dto.UpdateEventRequest) (dto.EventResponse, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

// EventHandler expõe os endpoints CRUD de eventos.
type EventHandler struct {
	svc EventServiceInterface
}

// NewEventHandler cria o handler com o serviço injetado via interface.
func NewEventHandler(svc EventServiceInterface) *EventHandler {
	return &EventHandler{svc: svc}
}

// RegisterRoutes monta as rotas de eventos no grupo autenticado fornecido.
func (h *EventHandler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.POST("/events", h.create)
	rg.GET("/events", h.list)
	rg.GET("/events/:id", h.getByID)
	rg.PATCH("/events/:id", h.update)
	rg.DELETE("/events/:id", h.delete)
}

// create — POST /api/v1/events
func (h *EventHandler) create(c *gin.Context) {
	var req dto.CreateEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondValidation(c, err)
		return
	}

	var createdBy *uuid.UUID
	if uid, ok := internalUserFromContext(c); ok {
		createdBy = &uid
	}

	resp, err := h.svc.Create(c.Request.Context(), req, createdBy)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, resp)
}

// getByID — GET /api/v1/events/:id
func (h *EventHandler) getByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		respondValidation(c, err)
		return
	}

	resp, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, resp)
}

// list — GET /api/v1/events?limit=&offset=
func (h *EventHandler) list(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	events, err := h.svc.List(c.Request.Context(), limit, offset)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": events})
}

// update — PATCH /api/v1/events/:id
func (h *EventHandler) update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		respondValidation(c, err)
		return
	}

	var req dto.UpdateEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondValidation(c, err)
		return
	}

	resp, err := h.svc.Update(c.Request.Context(), id, req)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, resp)
}

// delete — DELETE /api/v1/events/:id
func (h *EventHandler) delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		respondValidation(c, err)
		return
	}

	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
