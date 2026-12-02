# Plano de Execução — Implementação do Backend em Go e Integração

- **Status:** Pronto para Execução (Próxima Fase)
- **Data:** 2026-12-01
- **Coordenação:** `sinaliza-director`
- **Executores Principais:** `sinaliza-backend-data-engineer`, `sinaliza-software-architect`, `sinaliza-security-privacy-engineer`, `sinaliza-qa-engineer`, `sinaliza-frontend-engineer`

---

## 1. Pré-requisitos de Ambiente Verificados

- Go instalado no ambiente local: `go1.27.3 linux/amd64` (`/usr/local/go/bin/go`).
- Docker instalado no ambiente local (`/usr/bin/docker`) para subir PostgreSQL 16 e MinIO em desenvolvimento.
- Frontend Next.js preservado na raiz do repositório (`src/`), sem alterações destrutivas.

---

## 2. Sequência Exata de Implementação (Sprints do Backend Go)

### Sprint G1 — Bootstrap do Serviço Go, Docker Compose, OpenAPI e Migrations Iniciais
**Agentes:** `sinaliza-software-architect`, `sinaliza-backend-data-engineer`
1. Criar `docker-compose.yml` na raiz com:
   - `postgres:16-alpine` (porta `5432`, volume persistente, healthcheck).
   - `minio/minio` (armazenamento S3-compatível local para vídeos de desenvolvimento).
2. Inicializar `backend/go.mod` com dependências mínimas justificadas:
   - `github.com/go-chi/chi/v5`
   - `github.com/jackc/pgx/v5`
   - `github.com/golang-jwt/jwt/v5`
   - `golang.org/x/crypto` (Argon2id)
   - `github.com/google/uuid`
3. Criar `backend/cmd/api/main.go`, `internal/config/`, `internal/database/`, `internal/httpapi/` (router, `log/slog`, request ID, recovery, CORS configurável, RFC 7807 error writer, `GET /api/v1/health`).
4. Criar `backend/api/openapi.yaml` (OpenAPI 3.1) com os schemas e endpoints da v1.
5. Criar migrations SQL iniciais em `backend/migrations/`:
   - `000001_identity_and_preferences.up.sql` (`users`, `user_profiles`, `user_accessibility_preferences`, `refresh_tokens`)
   - `000002_courses_and_vocabulary.up.sql` (`courses`, `units`, `lessons`, `vocabulary_items`, `libras_sign_metadata`, `media_assets`)
   - `000003_exercises_and_progress.up.sql` (`exercises`, `exercise_options`, `user_course_enrollments`, `user_lesson_progress`, `user_exercise_attempts`, `user_review_items`, `user_study_days`)
6. Criar seed de desenvolvimento (`backend/seeds/dev_seed.sql`) claramente marcado como `draft` / ambiente de desenvolvimento (nunca produção).

**Critério de saída G1:** `docker compose up -d`, migrations aplicadas sem erro, `GET /api/v1/health` retornando `200 OK` com status do PostgreSQL e `go test ./...` passando.

### Sprint G2 — Autenticação, Autorização (RBAC), Perfil e Preferências de Acessibilidade
**Agentes:** `sinaliza-backend-data-engineer`, `sinaliza-security-privacy-engineer`, `sinaliza-qa-engineer`
1. Implementar `internal/auth/`: Argon2id, JWT access token (15 min), refresh token opaco com rotação e revogação, cookies `HttpOnly`/`SameSite=Lax`, rate limiting por IP/rota.
2. Implementar middlewares `RequireAuth` e `RequireRole("instructor", "admin")`.
3. Implementar `internal/profile/`: `GET /api/v1/me`, `PATCH /api/v1/me/profile`, `PATCH /api/v1/me/preferences`, `DELETE /api/v1/me` (LGPD).
4. Escrever testes de unidade e integração cobrindo: cadastro, login, falha genérica, rotação de refresh, reutilização bloqueada, acesso sem token (`401`), acesso cruzado bloqueado e tentativa de estudante em rota admin (`403`).

**Critério de saída G2:** 100% dos testes de auth/RBAC/perfil passando; revisão de segurança do `sinaliza-security-privacy-engineer` aprovada.

### Sprint G3 — Cursos, Trilha, Execução de Lições, Progresso e SRS
**Agentes:** `sinaliza-backend-data-engineer`, `sinaliza-libras-pedagogy`, `sinaliza-qa-engineer`
1. Implementar `internal/courses/`: catálogo multi-curso (`GET /api/v1/courses`), matrícula (`POST /api/v1/courses/{courseId}/enroll`) e trilha com status real (`GET /api/v1/courses/{courseId}/path`).
2. Implementar `internal/learning/`:
   - `GET /api/v1/lessons/{lessonId}` (omitindo `is_correct` e respeitando `show_gloss_hint`).
   - `POST /api/v1/lessons/{lessonId}/attempts` (validação server-side + feedback linguístico).
   - `POST /api/v1/lessons/{lessonId}/complete` (transação atômica: calcula aproveitamento, atualiza `user_lesson_progress`, desbloqueia próxima lição se >= 80%, registra `user_study_days` e inicializa itens em `user_review_items`).
3. Implementar `internal/review/`: motor SM-2 em Go puro (testado unitariamente), `GET /api/v1/reviews/due` e `POST /api/v1/reviews/{itemId}/submit`.
4. Implementar `GET /api/v1/progress/summary`.

**Critério de saída G3:** fluxo completo `cadastro -> matrícula -> lição -> conclusão -> desbloqueio -> revisão SRS -> progresso` validado por testes de integração reais contra PostgreSQL.

### Sprint G4 — Dicionário Visual, Mídia e Gestão Essencial de Conteúdo
**Agentes:** `sinaliza-backend-data-engineer`, `sinaliza-content-learning-designer`, `sinaliza-security-privacy-engineer`
1. Implementar `internal/dictionary/`: busca e filtros (termo, curso, categoria, parâmetro fonológico) retornando apenas itens `validated` em produção.
2. Implementar `internal/media/`: interface `Storage` com adaptador S3/MinIO, validação de MIME/tamanho para vídeos WebM/MP4 e imagens.
3. Implementar `internal/content/`: endpoints `/api/v1/admin/*` protegidos por RBAC para cadastro de vocabulário, mídia com licença/crédito obrigatório e transição de `validation_status`.

**Critério de saída G4:** OpenAPI 3.1 completo, testes de integração de dicionário/admin passando, auditoria de segurança do backend concluída.

### Sprint F1 (Integração Incremental do Frontend Next.js — Após G2/G3)
**Agentes:** `sinaliza-ux-ui-accessibility`, `sinaliza-frontend-engineer`, `sinaliza-qa-engineer`
1. Criar cliente HTTP tipado em `src/services/api/` alinhado a `backend/api/openapi.yaml` (sem reescrever o app).
2. Conectar `/login`, `/register`, `/profile` (com acessibilidade real), `/learn`, `/lesson/[id]` (com `SignVideoPlayer` real), `/progress`, e criar `/dictionary` e `/review`.
3. Executar limpeza controlada da Categoria C (remoção de emojis, mascote, vidas, moedas, XP cosmético, `/achievements`, `LessonCard.tsx`, `src/services/mock/` e `src/services/supabase/`).
4. Executar suíte E2E (Playwright + `axe-core` WCAG 2.2 AA).

---

## 3. Verificações Automatizadas Obrigatórias por Sprint

- **Backend Go:** `go vet ./...`, `go test -race ./...`
- **Frontend Next.js (na fase de integração):** `npx tsc --noEmit`, `npm run lint`, `npm run build`, testes unitários e E2E.
