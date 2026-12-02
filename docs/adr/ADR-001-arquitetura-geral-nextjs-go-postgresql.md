# ADR-001 — Arquitetura Geral: Next.js + Go + PostgreSQL + REST API (OpenAPI)

- **Status:** Aprovado (Decisão Arquitetural Definitiva)
- **Data:** 2026-12-01
- **Responsáveis:** `sinaliza-director`, `sinaliza-software-architect`, `sinaliza-backend-data-engineer`

---

## 1. Contexto

A auditoria inicial ([AUDITORIA_INICIAL_E_ROADMAP.md](../AUDITORIA_INICIAL_E_ROADMAP.md)) identificou uma contradição crítica no repositório: `next.config.ts` configura `output: "export"` (exportação estática), enquanto a documentação anterior propunha `@supabase/ssr`, Middleware, Server Actions e Route Handlers acoplados ao Supabase. Além disso, o projeto evolui para uma plataforma educacional **multi-curso** (começando por Libras) com regras de negócio próprias de progressão, revisão espaçada (SRS), curadoria de conteúdo e governança de validação linguística.

## 2. Decisão

Adotar uma arquitetura desacoplada em duas camadas principais dentro do mesmo repositório (monorepo enxuto), preservando integralmente o frontend Next.js existente sem reescrita:

1. **Frontend (`src/` na raiz — preservado):**
   - Manter Next.js 15 (App Router), React 19, TypeScript estrito, Tailwind CSS e shadcn/ui.
   - O frontend passa a atuar exclusivamente como camada de apresentação e interação acessível, consumindo a REST API versionada em Go via cliente HTTP tipado (gerado ou validado a partir do OpenAPI).
   - Remoção gradual dos dados mockados (`src/services/mock/`) e dos clientes Supabase não utilizados (`src/services/supabase/`) somente quando os endpoints reais correspondentes estiverem prontos e integrados.

2. **Backend de Negócio (`backend/` em Go):**
   - Implementar a API de negócio em **Go** (ambiente validado com Go 1.27; `go.mod` compatível com Go 1.23+).
   - **Roteador HTTP:** `github.com/go-chi/chi/v5` (leve, idiomático, 100% compatível com `net/http` padrão, suporte nativo a middlewares de logging, CORS, timeout e versionamento).
   - **Acesso ao Banco:** `github.com/jackc/pgx/v5` (`pgxpool`) com SQL explícito (sem ORM pesado), priorizando clareza, performance, controle transacional e tipagem segura.
   - **Migrations:** SQL puro versionado em `backend/migrations/` executado via `golang-migrate` (ou runner embutido no CLI de bootstrap).
   - **Arquitetura interna em Go (enxuta por domínio):**
     ```text
     backend/
     ├── cmd/api/main.go            # Entrypoint, wiring de dependências e graceful shutdown
     ├── internal/
     │   ├── config/                # Leitura e validação estrita de variáveis de ambiente
     │   ├── database/              # Conexão pgxpool, transações e healthcheck
     │   ├── httpapi/               # Router chi, middlewares (CORS, Auth, RBAC, RequestID, Recovery)
     │   ├── auth/                  # Cadastro, login, argon2id, JWT, refresh tokens
     │   ├── profile/               # Perfil do estudante e preferências de acessibilidade
     │   ├── courses/               # Cursos, unidades, lições e catálogo multi-curso
     │   ├── learning/              # Execução de lições, validação de respostas, progresso
     │   ├── dictionary/            # Dicionário visual e busca por glossa/tema/parâmetros
     │   ├── review/                # Motor de revisão espaçada (SRS)
     │   ├── content/               # Gestão essencial de conteúdo e fluxo de validação linguística
     │   └── media/                 # Interface de armazenamento (S3-compatível / local dev)
     ├── migrations/                # Migrations SQL ordenadas (000001_init.up.sql / .down.sql)
     ├── api/openapi.yaml           # Contrato OpenAPI 3.1 versionado (fonte de verdade)
     ├── go.mod
     └── Dockerfile
     ```

3. **Banco de Dados:**
   - **PostgreSQL 16** como única fonte de persistência relacional.
   - Ambiente local reproduzível via `docker-compose.yml` (PostgreSQL + armazenamento S3-compatível MinIO para vídeos em desenvolvimento).

4. **Integração e Contrato:**
   - **REST API versionada** sob o prefixo `/api/v1`.
   - **OpenAPI 3.1** mantido em `backend/api/openapi.yaml` como contrato formal entre backend Go e frontend Next.js.

## 3. Alternativas Consideradas

- **Manter apenas Next.js + Supabase (rejeitada):** criava acoplamento forte ao ecossistema Supabase e conflito direto com a estratégia estática de `next.config.ts`, além de dificultar testes isolados de regras de negócio (SRS, progressão, validação de conteúdo multi-curso).
- **Reescrever o frontend (rejeitada):** alto custo sem ganho real; o frontend Next.js já possui estrutura válida que deve ser evoluída incrementalmente.
- **Usar ORM completo em Go como GORM (rejeitada):** introduz abstração opaca, dificulta tuning de queries relacionais e viola o princípio de evitar complexidade desnecessária.

## 4. Consequências

- **Positivas:** separação nítida entre UI e regras de negócio; testes unitários e de integração rápidos em Go; independência de fornecedor (sem vendor lock-in); contrato explícito via OpenAPI; compatibilidade total do frontend Next.js tanto com deploy estático quanto com runtime Node/Vercel.
- **Trade-offs:** necessidade de gerenciar autenticação, migrations e observabilidade no backend Go (endereçados na ADR-002 e ADR-003) e manter `openapi.yaml` sincronizado com os handlers.
