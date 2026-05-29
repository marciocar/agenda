package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/marciocar/agenda/internal/repository"
	"github.com/marciocar/agenda/internal/service"
)

// Router agrega as dependências necessárias para registrar as rotas da API.
type Router struct {
	pool         *pgxpool.Pool
	eventHandler *EventHandler
}

// NewRouter monta a árvore de dependências (repository → service → handler)
// e devolve o agregador de rotas pronto para registro.
func NewRouter(pool *pgxpool.Pool) *Router {
	eventRepo := repository.NewEventRepository(pool)
	eventSvc := service.NewEventService(eventRepo)

	return &Router{
		pool:         pool,
		eventHandler: NewEventHandler(eventSvc),
	}
}

// Register monta o engine Gin com middlewares base e as rotas disponíveis.
func (r *Router) Register() *gin.Engine {
	engine := gin.New()
	engine.Use(gin.Logger(), gin.Recovery())

	// Health check — usado por orquestração/monitoramento on-premises.
	engine.GET("/health", r.healthCheck)

	// Grupo autenticado da API interna (stub de auth via X-Internal-User).
	api := engine.Group("/api/v1")
	api.Use(InternalAuthMiddleware())
	r.eventHandler.RegisterRoutes(api)

	// Rota pública (sem auth) — resolução de share link (SACOLA-43).
	// engine.GET("/public/:token", publicHandler.Resolve)

	return engine
}

// healthCheck verifica conectividade com o banco e responde o estado do serviço.
func (r *Router) healthCheck(c *gin.Context) {
	if err := r.pool.Ping(c.Request.Context()); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status": "unhealthy",
			"error":  "database unreachable",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
