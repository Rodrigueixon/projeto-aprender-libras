# Auditoria Geral de Qualidade, Segurança e Acessibilidade — Sinaliza

- **Data:** 2026-12-01
- **Coordenação:** `sinaliza-director`
- **Participação:** Todos os 10 agentes especialistas (`sinaliza-product-manager`, `sinaliza-libras-pedagogy`, `sinaliza-software-architect`, `sinaliza-ux-ui-accessibility`, `sinaliza-frontend-engineer`, `sinaliza-backend-data-engineer`, `sinaliza-content-learning-designer`, `sinaliza-qa-engineer`, `sinaliza-security-privacy-engineer`)
- **Escopo:** Auditoria profunda do backend Go (`backend/`), banco PostgreSQL (`backend/migrations/`), frontend Next.js (`src/`), dependências, segurança, privacidade (LGPD), acessibilidade (WCAG 2.2 AA) e testes.

---

## 1. Veredito Executivo da Auditoria

- **Status Técnico da Engenharia (MVP em Desenvolvimento/Staging):** **Aprovado com ressalvas registradas** — todas as falhas críticas de segurança e controle de acesso encontradas no código foram corrigidas e verificadas com testes automatizados (`go test -race` + PostgreSQL 16 + `tsc --noEmit` + `next build`).
- **Status para Abertura Pública em Produção:** **NÃO LIBERADO AINDA** — existem pendências obrigatórias fora do código puro (atualização de dependências `next`/`zod` apontadas pelo `npm audit`, gravação e validação linguística dos vídeos reais de Libras por pessoas surdas fluentes, publicação de páginas reais `/terms` e `/privacy` com revisão jurídica e definição formal sobre menores de idade sob o Art. 14 da LGPD). Conforme a política de qualidade, o produto não é declarado pronto para produção enquanto esses itens permanecerem abertos.

---

## 2. Achados da Auditoria, Correções Aplicadas e Pendências

| ID | Gravidade | Área | Evidência e Arquivo | Impacto | Correção Aplicada ou Recomendada | Resultado após Correção |
|---|---|---|---|---|---|---|
| **AUD-01** | **Crítica** | Autorização (RBAC) | `TransitionStatus` em `backend/internal/content/content.go` não verificava vínculo do instrutor (`ensureCourseAccess`) ao submeter, publicar ou arquivar conteúdo. | Um instrutor autenticado poderia alterar o status editorial de cursos de terceiros conhecendo o UUID. | **Corrigido:** adicionado `resolveEntityCourseID` + `ensureCourseAccess` em `TransitionStatus` e mapeamento explícito de `403 Forbidden` no handler. Criado teste negativo `TestCrossInstructorAuthorizationBlocked_RealPostgres`. | **Resolvido e verificado** (`PASS` em `go test -race`). |
| **AUD-02** | **Alta** | Segurança (Rate Limiting) | `backend/internal/http/router.go` e `cmd/api/main.go` não possuíam middleware de controle de taxa por IP. | Superfície aberta a abuso e rajadas excessivas contra a API Go. | **Corrigido:** implementado `middleware.NewRateLimiter(ctx, 120, time.Minute)` em `backend/internal/http/middleware/ratelimit.go` com limpeza periódica encerrada via `ctx.Done()` (zero vazamento de goroutines) e resposta RFC 7807 `429 Too Many Requests`. Criado `TestRateLimiterBlocksExcessRequests`. | **Resolvido e verificado** (`PASS` em `go test -race`). |
| **AUD-03** | **Alta** | Dependências Frontend | `npm audit --omit=dev` apontou 2 vulnerabilidades de gravidade alta (`postcss <=8.5.22` via `next@15.1.0` e `zod <4.6.6` — `GHSA-mrhx-c7xc-m3w5`) e 1 moderada. | Risco de vulnerabilidade em dependências transitivas/diretas no ambiente Next.js. | **Recomendada (aberta para janela de upgrade controlado):** planejar atualização controlada de `next` e `zod` com suíte de regressão completa (correção exige major bump de `next@16` / `zod@4`). | **Pendente** (bloqueio antes de produção pública). |
| **AUD-04** | **Alta** | Privacidade / LGPD / Menores | Páginas `/terms` e `/privacy` ainda não estão publicadas; fluxo de consentimento parental para menores de 18 anos (Art. 14 da LGPD) depende de decisão institucional; `DELETE /api/v1/me` ainda não executa remoção no Supabase Auth Admin API. | Impede declaração de conformidade jurídica completa sob a LGPD. Nunca afirmar conformidade apenas pela existência de texto de política. | **Recomendada (aberta):** aprovar política institucional sobre admissão de menores, redigir e revisar juridicamente Termos e Política de Privacidade e implementar exclusão completa de conta (`DELETE /api/v1/me`) antes do lançamento público. | **Pendente** (bloqueio antes de produção pública). |
| **AUD-05** | **Alta** | Rigor Linguístico e Mídias | Banco de produção ainda não possui vídeos reais gravados por pessoas surdas fluentes e validados por educadores de Libras. | Plataforma não deve abrir a estudantes finais sem conteúdo validado (`content_status = 'publicado'`). | **Recomendada (aberta):** executar gravação e validação editorial seguindo `docs/education/CONTENT_VALIDATION.md`. | **Pendente** (bloqueio de conteúdo para lançamento). |
| **AUD-06** | **Média** | Qualidade / ESLint | `npm run lint` (`next lint`) entra em modo interativo porque o repositório não possui `.eslintrc.json` configurado. | Dificulta execução não interativa em pipelines de CI. | **Recomendada:** adicionar configuração explícita de ESLint (`.eslintrc.json` ou flat config `eslint.config.mjs`) na etapa de CI/CD. | **Pendente** (não bloqueante para build; `next build` executa lint interno). |
| **AUD-07** | **Média** | Testes E2E / Acessibilidade Automatizada | Criados `playwright.config.ts` e `e2e/smoke.spec.ts`, porém `@playwright/test` e `@axe-core/playwright` não foram instalados no `package.json` para não inflar o ambiente local sem browsers. | Execução E2E automatizada em navegador real depende de instalação no pipeline de CI. | **Recomendada:** instalar `@playwright/test` e `@axe-core/playwright` no workflow de CI para rodar contra ambiente `staging`/local. | **Parcialmente resolvido** (suíte pronta em `e2e/smoke.spec.ts`). |
| **AUD-08** | **Baixa** | Upload Direto de Mídia S3 | `POST /api/v1/content/media` valida MIME, tamanho (<= 10 MB), licença e registra metadados no PostgreSQL, mas ainda não gera URL pré-assinada S3/MinIO automaticamente no Go. | Instrutores precisam fornecer `public_url` após upload externo até integração do SDK S3 em `internal/storage/`. | **Recomendada:** implementar adaptador S3/MinIO em `backend/internal/storage/` para emissão de URLs pré-assinadas (`PUT`). | **Pendente** (melhoria operacional do Estúdio). |

---

## 3. Verificação Técnica por Dimensão

### 3.1 Backend Go
- **Concorrência e Goroutines:** verificado com `go test -race ./...` em 100% dos pacotes — **0 data races**. A única goroutine de background (`RateLimiter`) encerra deterministicamente via `ctx.Done()`; servidor HTTP realiza graceful shutdown (`srv.Shutdown`) fechando `pgxpool.Close()`.
- **SQL Injection e Transações:** 100% das queries em `users`, `courses`, `lessons`, `exercises`, `dictionary`, `progress`, `reviews` e `content` usam parâmetros posicionais (`$1`, `$2`, ...); operações compostas usam `database.WithTx` com rollback automático em erro/panic.
- **Carga Proporcional (PostgreSQL 16 real):** `TestProportionalConcurrencyAndLoad_RealPostgres` executou **200 requisições concorrentes (20 workers)** contra `GET /api/v1/courses` com detector `-race` ativo: **0 falhas, `p95 = 125,26 ms`, `p99 = 280,67 ms`** (dentro do limite RNF-04 de `<= 300 ms`).

### 3.2 Banco de Dados (PostgreSQL 16)
- 4 migrations versionadas (`000001` a `000004`, pares `.up.sql`/`.down.sql`) aplicadas com sucesso: **19 tabelas**, `CHECK` constraints em todos os enums/intervalos, chaves estrangeiras com `ON DELETE CASCADE`/`SET NULL` e 18 índices (incluindo GIN full-text em português para o dicionário e índice composto `(user_id, next_review_at)` para SRS).
- Acesso restrito exclusivamente ao serviço Go; propagação segura de contexto para RLS opcional documentada em `docs/architecture/DATA_MODEL.md`.

### 3.3 Frontend Next.js e Acessibilidade (WCAG 2.2 AA)
- **Tipagem e Build:** `npx tsc --noEmit` (0 erros) e `next build` (`output: "standalone"`, 0 erros/warnings).
- **Zero Mocks e Zero Emojis:** `src/services/mock/` removido; verificação automatizada confirmou **0 emojis** em todo o diretório `src/`.
- **Acessibilidade verificada no código:**
  - Skip link (`Pular para o conteúdo principal`) em `src/app/layout.tsx`.
  - Navegação por teclado completa no player (`1`–`4`, `Enter`, `Espaço`, `Esc`), foco visível (`focus-visible:ring-2`), sem `<button>` dentro de `<Link>` em `LessonNode.tsx`.
  - `SignVideoPlayer` com reprodução, pausa, loop, velocidades (`0.5x`, `0.75x`, `1x`), tela cheia e zero dependência de áudio.
  - Preferências persistidas de Alto Contraste (`.high-contrast`) e Movimento Reduzido (`.reduced-motion` + `@media (prefers-reduced-motion: reduce)`) em `src/app/globals.css`.
  - Formulários com `<label htmlFor>` explícito e alertas `role="alert"` / `role="status"`.

---

## 4. Resumo das Evidências de Teste Executadas

- `go vet ./...`: aprovado (0 alertas).
- `DATABASE_URL=... go test -race -v ./...`: **100% PASS** (`auth`, `config`, `middleware`, `response`, `reviews`, `tests` — incluindo `TestFullAPILifecycle_RealPostgres`, `TestRateLimiterBlocksExcessRequests`, `TestCrossInstructorAuthorizationBlocked_RealPostgres`, `TestProportionalConcurrencyAndLoad_RealPostgres`, `TestFoundationEndpoints`, `TestReadyzReturns503WhenDatabaseDown`, `TestGracefulShutdown`, `TestPostgresIntegration_RealDatabase`).
- `npx tsc --noEmit`: aprovado (0 erros).
- `npm run build`: aprovado (0 erros).
- `npm audit --omit=dev`: executado e registrado em **AUD-03**.
