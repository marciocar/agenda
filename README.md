# agenda-api

API REST para gestão de eventos internos da equipe MagenPay.
Faz parte do Epic [SACOLA-34](https://marciocar.atlassian.net/browse/SACOLA-34).

## Stack

| Camada | Tecnologia |
|--------|-----------|
| Linguagem | Go 1.25 |
| HTTP | Gin v1.12 |
| Banco | PostgreSQL (pgx/v5) |
| Migrations | SQL puro versionado em `internal/db/migrations/` |

## Rodar localmente

```bash
# 1. Variáveis obrigatórias
export DATABASE_URL="postgres://user:pass@localhost:5432/agenda?sslmode=disable"
export HTTP_ADDR=":8080"   # opcional, default :8080

# 2. Aplicar migrations (em ordem)
for f in internal/db/migrations/*.up.sql; do
  psql $DATABASE_URL -f "$f"
done

# 3. Iniciar o servidor
go run ./cmd/agenda-api
# Servidor disponível em http://localhost:8080
```

## Endpoints disponíveis

| Método | Rota | Auth | Descrição |
|--------|------|------|-----------|
| `GET` | `/health` | — | Health check (DB ping) |
| `POST` | `/api/v1/events` | ✅ | Criar evento |
| `GET` | `/api/v1/events` | ✅ | Listar eventos (`?limit=&offset=`) |
| `GET` | `/api/v1/events/:id` | ✅ | Obter evento com sessões |
| `PATCH` | `/api/v1/events/:id` | ✅ | Atualizar evento (parcial) |
| `DELETE` | `/api/v1/events/:id` | ✅ | Remover evento |

**Autenticação:** header `X-Internal-User: <uuid>` em todas as rotas marcadas com ✅.
> Stub temporário — integração com auth real pendente (SACOLA-XX).

## Envelope de erro

```json
{ "error": { "code": "not_found", "message": "recurso não encontrado" } }
```

## Testes

```bash
go test ./...       # unit tests (sem banco)
go vet ./...
```

## Entidades de domínio (schema em `internal/db/migrations/`)

- **events** — evento com título, período, localização e share link opcional
- **sessions** — sessão vinculada a um evento
- **participants** — membros internos
- **rsvps** — confirmação de presença (endpoints em SACOLA-38)
- **comments** — comentários em sessões (endpoints em SACOLA-39)
