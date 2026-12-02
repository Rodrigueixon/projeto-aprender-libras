# Deploy, Ambientes e Operação — Sinaliza

- **Versão:** 1.0
- **Data:** 2026-12-01
- **Coordenação:** `sinaliza-director`
- **Responsáveis:** `sinaliza-software-architect`, `sinaliza-backend-data-engineer`, `sinaliza-frontend-engineer`, `sinaliza-security-privacy-engineer`, `sinaliza-qa-engineer`

> **NOTA OPERACIONAL:** Nenhum serviço pago foi contratado, nenhum DNS foi alterado e nenhuma publicação em produção foi executada automaticamente. Este documento estabelece o procedimento reproduzível para quando houver autorização explícita de lançamento.

---

## 1. Ambientes Padronizados

| Ambiente | Finalidade | Frontend (Next.js) | Backend (Go) | Banco (PostgreSQL) | Mídia (S3) |
|---|---|---|---|---|---|
| **Desenvolvimento (`development`)** | Trabalho diário local | `npm run dev` (`:3000`) | `go run ./cmd/api` (`:8080`) | Docker `postgres:16-alpine` | Docker `minio` (`:9000`) |
| **Testes (`test` / CI)** | Validação automática em PRs | `tsc`, `lint`, `build`, E2E | `gofmt`, `go vet`, `go test -race` | PostgreSQL 16 efêmero no GitHub Actions | Mock/local |
| **Homologação (`staging`)** | Validação pré-lançamento e testes de restauração | Container `Dockerfile.frontend` | Container `backend/Dockerfile` | PostgreSQL 16 gerenciado isolado | Bucket `sinaliza-media-staging` |
| **Produção (`production`)** | Uso oficial por estudantes e instrutores | Container `Dockerfile.frontend` ou Vercel | Container `backend/Dockerfile` | PostgreSQL 16 gerenciado com TLS e PITR | Cloudflare R2 / AWS S3 + CDN |

---

## 2. Execução Independente com Docker

### 2.1 Imagens e Regra de Zero Segredos
- **Frontend:** `Dockerfile.frontend` (multi-stage `node:20-alpine`, `output: "standalone"`, usuário não-root `sinaliza`). `.dockerignore` exclui `.env*`, `.git`, `backend/` e `docs/`.
- **Backend:** `backend/Dockerfile` (multi-stage `golang:alpine` -> `alpine:3.21`, binário estático `CGO_ENABLED=0`, usuário não-root `sinaliza`). `backend/.dockerignore` exclui `.env*`.
- **Nenhuma credencial secreta** é embutida nas imagens; segredos são injetados exclusivamente em runtime pelo orquestrador/secrets manager.

### 2.2 Execução Local
- Somente infraestrutura auxiliar (PostgreSQL + MinIO):
  ```bash
  docker compose up -d
  ```
- Stack completa em containers (`postgres` + `minio` + `api` + `web`):
  ```bash
  docker compose --profile full up --build
  ```

---

## 3. URLs, Domínios, HTTPS e CORS

| Serviço | Padrão de URL em Produção | Requisitos de Rede |
|---|---|---|
| Frontend Next.js | `https://sinaliza.<dominio>` | TLS 1.2+, HSTS, headers de segurança (`next.config.ts`) |
| Backend API Go | `https://api.sinaliza.<dominio>` | TLS 1.2+, proxy reverso (Caddy/Nginx/Cloudflare), rate limiting (`120 req/min/IP`) |
| Mídia CDN | `https://media.sinaliza.<dominio>` | HTTPS, `Range Requests`, `Cache-Control: public, max-age=31536000, immutable` |

- **CORS (`CORS_ALLOWED_ORIGINS`):** lista explícita das origens do frontend (ex.: `https://sinaliza.<dominio>`). O backend Go rejeita `CORS_ALLOWED_ORIGINS=*` na inicialização quando `APP_ENV=production`.

---

## 4. Variáveis de Ambiente

### Frontend Next.js (`.env.local` / runtime)
- `NEXT_PUBLIC_API_BASE_URL` — URL pública da API Go
- `NEXT_PUBLIC_SUPABASE_URL` — URL do projeto Supabase Auth (identidade apenas)
- `NEXT_PUBLIC_SUPABASE_ANON_KEY` — chave pública anônima do Supabase Auth
- `NEXT_PUBLIC_APP_URL` — URL pública do frontend

### Backend Go (`backend/.env` / secrets manager)
- `APP_ENV` (`development` | `staging` | `production`)
- `PORT` (padrão `8080`)
- `LOG_LEVEL` (`debug` | `info` | `warn` | `error`)
- `DATABASE_URL` (com `sslmode=require` em staging/produção)
- `DB_MAX_CONNS`, `DB_MIN_CONNS`, `DB_MAX_CONN_LIFETIME`, `DB_MAX_CONN_IDLE_TIME`
- `CORS_ALLOWED_ORIGINS`
- `SUPABASE_JWKS_URL` (recomendado em produção) ou `SUPABASE_JWT_SECRET`
- `SUPABASE_ISSUER`, `SUPABASE_AUDIENCE`

---

## 5. Health Checks, Logs e Monitoramento

- **Liveness:** `GET /healthz` (`200 OK` quando o processo HTTP está ativo).
- **Readiness:** `GET /readyz` (`200 OK` somente quando `pgxpool.Ping` responde em <= 2 s; `503` RFC 7807 caso contrário).
- **Versão:** `GET /api/v1/version` (serviço, `api_version`, `version`, `commit`, `environment`).
- **Logs Estruturados:** JSON em `stdout` via `log/slog` contendo `request_id`, `method`, `path`, `status`, `bytes` e `duration_ms`, nunca registrando tokens, senhas ou dados pessoais sensíveis.
- **Monitoramento Recomendado:** alertas automáticos para falhas consecutivas em `/readyz`, taxa de erros `5xx > 1%`, latência `p95 > 300 ms` e esgotamento do pool PostgreSQL.

---

## 6. Migrations, Backups e Rollback

### 6.1 Aplicação de Migrations
Aplicar migrations versionadas em ordem crescente **antes** de promover uma nova imagem da API:
```bash
for f in backend/migrations/*.up.sql; do
  psql -v ON_ERROR_STOP=1 "$DATABASE_URL" -f "$f"
done
```
*(Ou via `golang-migrate`: `migrate -path backend/migrations -database "$DATABASE_URL" up`.)*

### 6.2 Backups e Recuperação
- Backups diários automatizados do PostgreSQL (snapshots gerenciados com Point-in-Time Recovery ou `pg_dump --format=custom` criptografado em armazenamento separado), retenção mínima de 14 a 30 dias.
- Executar simulado de restauração em `staging` antes de releases maiores.

### 6.3 Procedimento de Rollback
1. **Aplicação (Go / Next.js):** reimplantar imediatamente a tag/digest anterior da imagem Docker verificada no registry.
2. **Banco de Dados:** preferir migrations retrocompatíveis (*expand-and-contract*). Em caso de reversão necessária, executar o `.down.sql` correspondente apenas após validar impacto sobre dados gravados após o deploy (ou restaurar snapshot PITR em caso de corrupção).

---

## 7. Portão de CI/CD e Critérios Pré-Lançamento

A pipeline `.github/workflows/ci.yml` bloqueia automaticamente builds que falhem em: `gofmt`, `go vet`, migrations PostgreSQL, `go test -race ./...`, ausência de emojis em `src/`, `npx tsc --noEmit`, `npm run lint`, `npm run build` e build de verificação das duas imagens Docker.

Antes da abertura pública em produção, concluir ainda os 3 bloqueios externos registrados em [FINAL_QUALITY_AUDIT.md](../quality/FINAL_QUALITY_AUDIT.md):
1. Atualização controlada de dependências frontend (`AUD-03`).
2. Páginas legais `/terms` e `/privacy` revisadas juridicamente + definição de menores de idade (LGPD Art. 14) (`AUD-04`).
3. Gravação e validação linguística dos vídeos reais de Libras por pessoas surdas fluentes e educadores (`AUD-05`).
