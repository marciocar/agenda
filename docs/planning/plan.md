# Plan — SACOLA-35: Modelagem de Dados e API REST da Agenda

> Gerado em: 2026-05-29 | Branch: `feature/sacola-35-agenda-api`

---

## Status Geral

| Fase | Subtask | SP | Status |
|------|---------|-----|--------|
| Fase 1 | SACOLA-40 — Schema + Bootstrap Go | 5 | ✅ Concluída |
| Fase 2 | SACOLA-41 — CRUD Eventos | 5 | ✅ Concluída |
| Fase 3 | SACOLA-42 — CRUD Sessões | 3 | ⏳ Aguardando |
| Fase 4 | SACOLA-43 — Share Link Público | 3 | ⏳ Aguardando |
| Fase 5 | SACOLA-44 — Validação e Testes | 5 | ⏳ Aguardando |

---

## Fase 1 — SACOLA-40: Schema + Bootstrap Go

**Subtask**: [SACOLA-40](https://marciocar.atlassian.net/browse/SACOLA-40)
**Status**: ✅ Concluída — 2026-05-29

### Checklist

- [x] `go mod init github.com/marciocar/agenda` + deps (gin v1.12, pgx/v5, uuid)
- [x] Estrutura de diretórios criada (cmd/, internal/{handlers,service,repository,domain,dto,db})
- [x] Domain entities: `event.go`, `session.go`, `participant.go` (+ RSVP/Comment), `errors.go`
- [x] Migrations SQL (up/down): 0001 events, 0002 sessions, 0003 participants, 0004 rsvps, 0005 comments
- [x] `internal/repository/postgres.go` — pool pgxpool (MaxConns=10) + ping
- [x] `cmd/agenda-api/main.go` — bootstrap: config env, db, gin, graceful shutdown
- [x] `internal/handlers/router.go` — skeleton + /health

### Notas / Decisões
- **slog** (stdlib) para logging JSON estruturado — sem dep externa.
- **golang-migrate**: migrations em formato CLI-compatível (`NNNN_nome.up/down.sql`). Runner em código **NÃO** foi embutido nesta fase — aplicar via `migrate -path internal/db/migrations -database $DATABASE_URL up`. Avaliar embutir no boot na Fase 2 se desejado.
- **pgcrypto** habilitado na migration 0001 (`gen_random_uuid()`).
- Campos nullable modelados como ponteiros (`*string`, `*int`, `*uuid.UUID`).
- `validator/v10` já disponível via Gin binding (usar tags `binding` nos DTOs nas próximas fases).
- Validação: `go build ./...` ✅ | `go vet ./...` ✅ | `gofmt -l` ✅
- ⚠️ Para Fase 2: o middleware de auth interno está comentado em `router.go` — precisa ser integrado/mockado antes de expor os endpoints CRUD.

---

## Fase 2 — SACOLA-41: CRUD Eventos

**Subtask**: [SACOLA-41](https://marciocar.atlassian.net/browse/SACOLA-41)
**Status**: ✅ Concluída — 2026-05-29

### Checklist

- [x] `internal/dto/event_dto.go` — CreateEventRequest, UpdateEventRequest, EventResponse (+ SessionResponse aninhado)
- [x] `internal/repository/event_repository.go` — CRUD SQL (pgx) + update parcial dinâmico + ListSessionsByEvent
- [x] `internal/service/event_service.go` — regras + validação de período (ends_at > starts_at)
- [x] `internal/handlers/event_handler.go` — rotas Gin: POST/GET/GET-list/PATCH/DELETE
- [x] `internal/handlers/middleware.go` — stub auth X-Internal-User (opção A)
- [x] `internal/handlers/response.go` — mapeamento erro domínio → HTTP
- [x] Rotas registradas em `router.go` (grupo /api/v1 autenticado)
- [x] Smoke test routing+auth+validação: 401/401/422 ✅

### Notas / Decisões
- **GET /:id retorna sessões aninhadas** via `ListSessionsByEvent` (read-only no event_repository). Escrita de sessões fica na Fase 3.
- **`SessionResponse` está em `event_dto.go`** — Fase 3 deve reusar (avaliar mover para `session_dto.go`).
- **Update parcial dinâmico**: SQL montado só com campos não-nulos; ponteiros distinguem "não enviado" de "vazio".
- **Auth ainda é stub** (TODO em middleware.go) — integração real pendente.
- Validação: `go build` ✅ | `go vet` ✅ | `gofmt -l` ✅

---

## Fase 3 — SACOLA-42: CRUD Sessões

**Subtask**: [SACOLA-42](https://marciocar.atlassian.net/browse/SACOLA-42)
**Status**: ⏳ Aguardando Fase 2

### Checklist

- [ ] `internal/dto/session_dto.go`
- [ ] `internal/repository/session_repository.go`
- [ ] `internal/service/session_service.go`
- [ ] `internal/handlers/session_handler.go` — POST/GET-list/PATCH/DELETE
- [ ] Validação: sessão não pode começar antes/depois do evento pai

---

## Fase 4 — SACOLA-43: Share Link Público

**Subtask**: [SACOLA-43](https://marciocar.atlassian.net/browse/SACOLA-43)
**Status**: ⏳ Aguardando Fase 3

### Checklist

- [ ] `internal/service/share_service.go` — gera token (crypto/rand 32B → base64url)
- [ ] `POST /api/v1/events/:id/share` — ativa token, persiste em events.share_token
- [ ] `DELETE /api/v1/events/:id/share` — revoga (sets NULL)
- [ ] `internal/handlers/public_handler.go` — GET /public/:token (sem auth)
- [ ] Página pública: retorna evento + sessões SEM dados pessoais (LGPD)

---

## Fase 5 — SACOLA-44: Validação e Testes de Contrato

**Subtask**: [SACOLA-44](https://marciocar.atlassian.net/browse/SACOLA-44)
**Status**: ⏳ Aguardando Fase 4

### Checklist

- [ ] Schemas de validação revisados (binding tags Gin em todos os DTOs)
- [ ] Testes de integração: happy path por endpoint
- [ ] Testes de integração: error cases (404, 422, conflito de datas)
- [ ] `api/openapi.yaml` gerado e válido
- [ ] Testes de contrato alinhados a SACOLA-36/37/38 (schemas de response)
