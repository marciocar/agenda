// Command agenda-api é o ponto de entrada do serviço HTTP da Agenda Interativa.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/marciocar/agenda/internal/handlers"
	"github.com/marciocar/agenda/internal/repository"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	if err := run(logger); err != nil {
		logger.Error("falha ao iniciar serviço", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return errors.New("variável de ambiente DATABASE_URL é obrigatória")
	}

	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	ctx := context.Background()

	pool, err := repository.NewPool(ctx, dsn)
	if err != nil {
		return err
	}
	defer pool.Close()
	logger.Info("conexão com PostgreSQL estabelecida")

	router := handlers.NewRouter(pool)
	engine := router.Register()

	srv := &http.Server{
		Addr:              addr,
		Handler:           engine,
		ReadHeaderTimeout: 10 * time.Second,
	}

	// Inicia o servidor em goroutine para permitir graceful shutdown.
	serverErr := make(chan error, 1)
	go func() {
		logger.Info("servidor HTTP escutando", "addr", addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	// Aguarda sinal de término ou erro do servidor.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-serverErr:
		return err
	case sig := <-quit:
		logger.Info("sinal de término recebido, encerrando", "signal", sig.String())
	}

	// Graceful shutdown com timeout.
	shutdownCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		return err
	}

	logger.Info("serviço encerrado com sucesso")
	return nil
}
