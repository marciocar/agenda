# Contexto — SACOLA-35: Modelagem de Dados e API REST da Agenda

> **Sessão**: `sacola-35-agenda-api`
> **Branch**: `feature/sacola-35-agenda-api` (criado a partir de `main`)
> **Provider**: Jira Cloud (`marciocar.atlassian.net`)
> **Criado em**: 2026-05-29

---

## 📋 Identificação da Task

| Campo | Valor |
|-------|-------|
| **Story** | [SACOLA-35](https://marciocar.atlassian.net/browse/SACOLA-35) — Modelagem de Dados e API REST da Agenda |
| **Epic** | [SACOLA-34](https://marciocar.atlassian.net/browse/SACOLA-34) — Agenda Interativa de Eventos (Single-Page com RSVP e Compartilhamento Público) |
| **Tipo** | História |
| **Status inicial** | A fazer → In Progress |
| **Story Points** | 21 SP (soma das subtasks) |

---

## 🎯 Por que (Contexto)

A Agenda Interativa de Eventos é uma feature de **uso interno da equipe MagenPay** — um calendário operacional para gerenciar eventos, suas sessões e a participação (RSVP) da equipe, com possibilidade de compartilhar uma visão pública (single-page) via link único.

SACOLA-35 é a **fundação backend** do Epic: sem o schema de dados e a API REST, nenhuma das demais stories (UI, página pública, RSVP, comentários) pode avançar.

## 🎲 Objetivo

Entregar o backend completo da Agenda:
1. Schema de dados modelado e migrado (Event, Session, Participant, RSVP, Comment)
2. API REST CRUD para Eventos e Sessões
3. Endpoint de geração/resolução de share link público (token único, sem auth)
4. Validação de entrada + testes de contrato alinhados aos consumers

## 🛠️ Abordagem (Direcional)

- **Linguagem**: Go (conforme ADR-001)
- **Framework HTTP**: Gin
- **Persistência**: PostgreSQL (fonte de verdade, conforme project-charter)
- **Estrutura**: handlers em `/internal/handlers/`
- **Migrations**: arquivos SQL versionados em `/internal/db/migrations/` (ou `golang-migrate`)

## 🧪 Como Testar

- Testes de integração por endpoint (happy path + casos de erro)
- Testes de contrato validando os schemas consumidos por SACOLA-36/37/38
- Documentação OpenAPI/Swagger gerada e validada

## 🔗 Dependências

- **Bloqueia**: SACOLA-36 (UI), SACOLA-37 (Página Pública), SACOLA-38 (RSVP), SACOLA-39 (Comentários)
- **Token público (SACOLA-43)** alimenta diretamente a Página Pública (SACOLA-37)
- **Bootstrap necessário**: repositório ainda não tem `go.mod` nem estrutura Go — a primeira fase inclui scaffolding inicial

## ⛔ Restrições / Suposições

- Infraestrutura on-premises (sem cloud auto-scaling)
- LGPD: privacy by design (dados de participantes internos)
- HMAC-SHA256 padrão de webhooks da casa (não aplicável a esta story, mas manter consistência)
- **Suposição**: como é uso interno, autenticação dos endpoints CRUD usa o mesmo mecanismo de auth interno da plataforma; a página pública (`GET /public/:token`) é a única rota sem auth

---

## 🗺️ Phase-Subtask Mapping

| Fase | Subtask | SP | Descrição |
|------|---------|-----|-----------|
| Fase 1 | [SACOLA-40](https://marciocar.atlassian.net/browse/SACOLA-40) | 5 | Design e Modelagem do Schema de BD + bootstrap Go |
| Fase 2 | [SACOLA-41](https://marciocar.atlassian.net/browse/SACOLA-41) | 5 | Endpoints CRUD — Eventos |
| Fase 3 | [SACOLA-42](https://marciocar.atlassian.net/browse/SACOLA-42) | 3 | Endpoints CRUD — Sessões |
| Fase 4 | [SACOLA-43](https://marciocar.atlassian.net/browse/SACOLA-43) | 3 | Share Link Único (Token Público) |
| Fase 5 | [SACOLA-44](https://marciocar.atlassian.net/browse/SACOLA-44) | 5 | Validação e Testes de Contrato |

---

## ❓ Clarificações Confirmadas

| # | Pergunta | Resposta |
|---|----------|----------|
| 1 | Repositório | Mesmo repo (`onion-magen`), branch `feature/sacola-35-agenda-api` |
| 2 | Framework HTTP | **Gin** |
| 3 | Estrutura de pastas | `/internal/handlers/` |
| 4 | Público-alvo | **Interno** — calendário operacional da equipe MagenPay |

> **⚠️ Nota**: O repositório ainda não possui scaffolding Go. A Fase 1 inclui inicialização (`go mod init`, estrutura de diretórios, conexão PostgreSQL).
