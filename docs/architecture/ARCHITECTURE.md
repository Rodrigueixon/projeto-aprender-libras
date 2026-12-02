# Arquitetura Definitiva — Sinaliza

- **Versão:** 2.0 (Arquitetura Definitiva — Next.js + Go + PostgreSQL + OpenAPI)
- **Data:** 2026-12-01
- **Coordenação:** `sinaliza-director`
- **Especialistas Envolvidos:** `sinaliza-software-architect`, `sinaliza-backend-data-engineer`, `sinaliza-frontend-engineer`, `sinaliza-security-privacy-engineer`
- **Nota de Governança:** Este documento e os ADRs em `docs/architecture/` consolidam a arquitetura definitiva do Sinaliza, substituindo especificações preliminares anteriores (`docs/ARQUITETURA_TECNICA_LIBRAS.md` e rascunhos em `docs/adr/`).

---

## 1. Visão Geral da Arquitetura

O **Sinaliza** adota uma arquitetura desacoplada orientada a serviços independentes, projetada para suportar **múltiplos cursos** (iniciando por **Libras**) com foco exclusivo em aprendizagem visual, acessibilidade (WCAG 2.2 AA), rigor linguístico e privacidade por padrão:

- **Frontend (Next.js existente preservado):** responsável exclusivamente por apresentação, acessibilidade, navegação, player visual de vídeos e experiência de estudo. **Não acessa tabelas de negócio no banco diretamente.**
- **Identidade (Supabase Auth):** responsável exclusivamente por autenticação de identidade (cadastro, login, recuperação de senha, verificação de e-mail e emissão de JWT), aproveitando a base já instalada no repositório.
- **Backend de Negócio (Go):** única camada autorizada de regras de negócio, autorização (RBAC), validação de respostas, progressão curricular, revisão espaçada (SRS), dicionário visual, gestão de conteúdo e acesso ao banco de dados.
- **Banco de Dados (PostgreSQL 16):** persistência relacional exclusiva do backend Go, com migrations versionadas, integridade referencial estrita e transações atômicas.
- **Armazenamento Audiovisual (S3-compatível):** armazenamento independente de vídeos em Libras e imagens didáticas (MinIO em desenvolvimento; Cloudflare R2 ou AWS S3 em produção), com entrega via HTTPS/CDN.
- **Contrato de Integração:** REST API JSON versionada sob `/api/v1` especificada formalmente em **OpenAPI 3.1**.

```mermaid
flowchart TD
    Browser["Navegador do Estudante / Instrutor"]

    subgraph FrontendLayer["Frontend - Next.js App Router"]
        NextApp["Next.js 15 + React 19 + TS + Tailwind + shadcn/ui"]
        ApiClient["API Client Tipado (OpenAPI -> TS)"]
        AuthClient["Supabase Auth Client (Identidade apenas)"]
    end

    subgraph IdentityLayer["Provedor de Identidade"]
        SupaAuth["Supabase Auth (GoTrue / JWKS)"]
    end

    subgraph BackendLayer["Backend de Negócio - Go"]
        GoRouter["HTTP Router (net/http + chi/v5)"]
        GoMW["Middlewares (RequestID, Logging, CORS, JWT Auth, RBAC, RateLimit)"]
        GoServices["Camada de Serviços (Courses, Learning, Dictionary, Review SRS, Profile, Content)"]
        GoRepos["Repositórios PostgreSQL (pgx/v5)"]
        MediaSvc["Media Service (Pre-signed URLs / Validação)"]
    end

    subgraph DataLayer["Persistência e Mídia"]
        PG[("PostgreSQL 16 (Banco de Negócio)")]
        S3[("Object Storage S3-Compatível (MinIO / R2 / S3)")]
    end

    Browser --> NextApp
    NextApp --> AuthClient
    NextApp --> ApiClient
    AuthClient -->|"Login / Cadastro / Refresh JWT"| SupaAuth
    ApiClient -->|"REST JSON /api/v1 + Bearer JWT"| GoRouter
    GoRouter --> GoMW
    GoMW -->|"Valida assinatura JWT via JWKS"| SupaAuth
    GoMW --> GoServices
    GoServices --> GoRepos
    GoServices --> MediaSvc
    GoRepos -->|"SQL Parametrizado + Transações"| PG
    MediaSvc -->|"Upload assinado / Leitura CDN"| S3
    Browser -->|"Streaming HTTPS de Vídeos WebM/MP4"| S3
```

---

## 2. Auditoria da Arquitetura Atual e Pontos de Integração com Supabase

A inspeção integral do repositório identificou exatamente onde o Supabase está presente hoje:

| Arquivo | Situação Atual | Destino na Arquitetura Definitiva |
|---|---|---|
| `package.json` | Declara `@supabase/ssr` (`^0.5.2`) e `@supabase/supabase-js` (`^2.47.10`) | Manter exclusivamente para **Supabase Auth** no frontend; proibir uso de `.from(...)` para tabelas de negócio. |
| `src/services/supabase/client.ts` | Cria `createBrowserClient<Database>` com fallbacks hardcoded (`exemplo-sinaliza.supabase.co`), mas **nunca é importado** | Refatorar para cliente dedicado apenas à autenticação (`auth`), removendo fallbacks silenciosos e tipagem de tabelas de negócio. |
| `src/services/supabase/server.ts` | Cria `createServerClient` usando `cookies()` de `next/headers`, **incompatível com `output: "export"`** e nunca importado | Alinhar ao runtime Node/SSR do Next.js (ver `ADR-005-DEPLOYMENT.md`) exclusivamente para leitura/refresh de sessão Auth em Server Components e Middleware. |
| `src/types/database.types.ts` | Tipagem manual incompleta de 5 tabelas (incluindo `lives`, `coins`, `streak_freeze_count`) | Deprecar e remover quando o frontend migrar para tipos gerados a partir do OpenAPI (`src/types/api.generated.ts`). |
| `.env.example` | Contém `NEXT_PUBLIC_SUPABASE_URL`, `NEXT_PUBLIC_SUPABASE_ANON_KEY`, `SUPABASE_SERVICE_ROLE_KEY` e `GEMINI_API_KEY` | Remover `SUPABASE_SERVICE_ROLE_KEY` e `GEMINI_API_KEY` do frontend; adicionar `NEXT_PUBLIC_API_BASE_URL` e variáveis dedicadas no `backend/.env.example`. |
| `next.config.ts` | Configura `output: "export"`, `basePath` para GitHub Pages e `images: { unoptimized: true }` | Substituir por runtime compatível com Next.js SSR (`output: "standalone"` para container ou deploy nativo) conforme `ADR-005-DEPLOYMENT.md`. |

---

## 3. Arquitetura do Frontend (Next.js Preservado)

O frontend existente em `src/` é preservado e evoluído de forma incremental sem reescrita:

### 3.1 Separação de Responsabilidades
- **`src/app/` (App Router):** páginas, layouts, metadados, loading/error boundaries e proteção de rotas via `src/middleware.ts` (verificando sessão de identidade).
- **`src/components/`:** componentes primitivos (`ui/` com shadcn/ui) e compartilhados (`common/`, `layout/`), 100% livres de lógica de negócio, sem emojis e em conformidade com WCAG 2.2 AA.
- **`src/features/`:** módulos por domínio (`auth/`, `curriculum/`, `lesson-player/`, `dictionary/`, `review/`, `progress/`, `profile/`, `admin-content/`).
- **`src/services/api/` (Novo — API Client):** cliente HTTP centralizado para `/api/v1` com:
  - Injeção automática do token de acesso (`Authorization: Bearer <token>`) obtido da sessão autenticada.
  - Tratamento padronizado de respostas RFC 7807 (`ApiError`), diferenciando erros de validação (`400`/`422`), sessão expirada (`401`), acesso negado (`403`), recurso inexistente (`404`) e falhas transitórias (`5xx`).
  - Retry seguro apenas para erros de rede em requisições idempotentes (`GET`) e renovação única de sessão em `401` antes de redirecionar para `/login`.
- **`src/types/api.generated.ts`:** tipos TypeScript gerados diretamente de `backend/api/openapi.yaml` (via `openapi-typescript`), garantindo contrato único ponta a ponta.
- **`src/schemas/`:** schemas Zod para validação imediata de formulários no cliente (complementando a validação obrigatória no backend Go).

### 3.2 Gestão de Sessão e Estados de Interface
- **Sessão:** gerenciada pelo Supabase Auth (cookies `HttpOnly` via `@supabase/ssr` em runtime Next.js compatível). O frontend nunca armazena tokens em `localStorage` manualmente.
- **Estados obrigatórios em todas as telas assíncronas:** `loading` (skeleton acessível com `aria-busy`), `empty` (estado vazio claro e acionável), `error` (mensagem compreensível + ação de tentar novamente) e `success`.

---

## 4. Arquitetura do Backend de Negócio (Go)

Detalhada na [ADR-001-BACKEND-GO.md](./ADR-001-BACKEND-GO.md). Resumo estrutural:

- **Módulo independente em `backend/`:** `github.com/Rodrigueixon/projeto-aprender-libras/backend`.
- **Roteamento:** `net/http` padrão + `github.com/go-chi/chi/v5`.
- **Camadas explícitas:** `handler` (HTTP/JSON/validação de entrada) -> `service` (regras de negócio, transações, SRS, progressão) -> `repository` (SQL explícito com `pgx/v5`).
- **Injeção de dependências:** explícita via construtores em `cmd/api/main.go` (sem frameworks de reflexão ou mágica).
- **Observabilidade:** logs estruturados JSON com `log/slog`, correlação por `X-Request-ID`, métricas básicas de latência/status e `GET /api/v1/health` (liveness + readiness do PostgreSQL).

---

## 5. Resumo das Decisões Arquiteturais (Índice de ADRs)

| ADR | Tema | Decisão Principal |
|---|---|---|
| [ADR-001](./ADR-001-BACKEND-GO.md) | Backend Go | Serviço independente em Go com `net/http` + `chi/v5`, camadas `handler/service/repository`, DI explícita, `pgx/v5` e `log/slog`. |
| [ADR-002](./ADR-002-AUTHENTICATION.md) | Autenticação e Autorização | **Supabase Auth** exclusivamente para identidade + validação de JWT via JWKS e RBAC no backend Go, protegido atrás da interface `AuthVerifier`. |
| [ADR-003](./ADR-003-DATABASE.md) | Banco de Dados | PostgreSQL 16 exclusivo do backend Go, migrations SQL versionadas, schema multi-curso com metadados de Libras e proteção estrita dos dados dos estudantes. |
| [ADR-004](./ADR-004-MEDIA-STORAGE.md) | Armazenamento Audiovisual | Object Storage compatível com S3 (MinIO local; R2/S3 em produção), uploads pré-assinados por instrutores/admins, vídeos WebM/MP4 com governança de licença e cessão de imagem. |
| [ADR-005](./ADR-005-DEPLOYMENT.md) | Implantação e Ambientes | Substituição de `output: "export"` (GitHub Pages) por deploy com runtime Next.js + container Go + PostgreSQL gerenciado + S3/CDN, HTTPS, logs e backups automatizados. |
| [API_CONTRACT.md](./API_CONTRACT.md) | Contratos de API | Especificação da REST API `/api/v1`, padrões OpenAPI 3.1, RFC 7807, paginação, segurança e catálogo de endpoints. |

---

## 6. Estratégia Integrada de Testes

| Camada | Ferramenta | Escopo |
|---|---|---|
| Backend Go — Unitários | `go test -race` | Regras de domínio (SRS SM-2, progressão >= 80%, validação de payload, RBAC, verificador JWT com chaves de teste). |
| Backend Go — Integração | `go test` + PostgreSQL container | Repositórios SQL, transações atômicas de conclusão de lição, migrations `up`/`down`, endpoints HTTP completos e casos negativos (`401`, `403`, acesso cruzado). |
| Contrato API | Validação OpenAPI 3.1 | Garantir aderência entre `backend/api/openapi.yaml`, handlers Go e tipos TS gerados. |
| Frontend — Unitários/Componentes | Vitest + React Testing Library | `SignVideoPlayer`, formulários Zod, `FeedbackBanner`, estados de erro/loading e API client. |
| E2E e Acessibilidade | Playwright + `@axe-core/playwright` | Fluxo completo (`login -> trilha -> lição -> conclusão -> revisão -> dicionário -> perfil`), navegação 100% por teclado, responsividade e 0 violações críticas WCAG 2.2 AA. |
