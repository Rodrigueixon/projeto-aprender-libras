# ADR-001 — Arquitetura do Backend de Negócio em Go

- **Status:** Aprovado
- **Data:** 2026-12-01
- **Responsáveis:** `sinaliza-software-architect`, `sinaliza-backend-data-engineer`, `sinaliza-security-privacy-engineer`

---

## 1. Contexto

O Sinaliza necessita de uma camada de backend dedicada, independente e testável para concentrar todas as regras de negócio da plataforma multi-curso: validação de respostas de exercícios, progressão curricular, motor de repetição espaçada (SRS), dicionário visual de Libras, governança de conteúdo e autorização (RBAC). O frontend Next.js não pode acessar diretamente tabelas de negócio no banco de dados.

## 2. Decisão

Implementar o backend de negócio como um módulo **Go** independente em `backend/` dentro do repositório, priorizando a biblioteca padrão (`net/http`, `log/slog`, `context`) combinada apenas com bibliotecas enxutas e estáveis:

### 2.1 Organização do Módulo Go
```text
backend/
├── cmd/
│   └── api/
│       └── main.go              # Bootstrap, leitura de config, DI explícita, graceful shutdown
├── internal/
│   ├── config/                  # Carregamento e validação fail-fast de variáveis de ambiente
│   ├── database/                # Pool pgx/v5, helper transacional (WithTx) e healthcheck
│   ├── platform/
│   │   ├── httpresp/            # Serialização JSON e erros padronizados RFC 7807
│   │   ├── middleware/          # RequestID, StructuredLogger, Recoverer, CORS, RateLimit, Auth, RBAC
│   │   └── validator/           # Validação explícita de structs/payloads
│   ├── auth/                    # Interface AuthVerifier, validação JWT/JWKS, resolução de usuário local
│   ├── profile/                 # handler.go, service.go, repository.go (perfil + acessibilidade + LGPD)
│   ├── courses/                 # handler.go, service.go, repository.go (catálogo multi-curso + trilha)
│   ├── learning/                # handler.go, service.go, repository.go (lições, tentativas, conclusão)
│   ├── dictionary/              # handler.go, service.go, repository.go (busca e ficha de sinais)
│   ├── review/                  # handler.go, service.go, repository.go, sm2.go (revisão espaçada)
│   ├── content/                 # handler.go, service.go, repository.go (curadoria e validação linguística)
│   └── media/                   # interface Storage + adaptador S3-compatível + validação de upload
├── migrations/                  # Migrations SQL versionadas (up/down)
├── api/
│   └── openapi.yaml             # Contrato OpenAPI 3.1 (fonte de verdade)
├── seeds/                       # Seeds exclusivamente para desenvolvimento local
├── go.mod
├── go.sum
└── Dockerfile
```

### 2.2 Roteamento HTTP: `net/http` + `chi/v5`
- Adotar `github.com/go-chi/chi/v5` sobre `net/http` padrão.
- **Justificativa:** `chi` é 100% compatível com `http.Handler` e `http.HandlerFunc` da biblioteca padrão, tem zero dependências externas, oferece agrupamento limpo de rotas (`/api/v1`), middlewares composáveis por grupo (ex.: grupo `/admin` com `RequireRole`) e suporte idiomático a parâmetros de rota.

### 2.3 Separação de Camadas e Injeção de Dependências
- **Handlers (`handler.go`):** decodificação JSON com limite de tamanho (`http.MaxBytesReader`), validação sintática de entrada, extração de identidade do `context.Context`, chamada ao serviço e serialização de resposta/erro RFC 7807. Sem SQL e sem regra de negócio.
- **Serviços (`service.go`):** regras de negócio puras (cálculo de domínio, algoritmo SM-2, desbloqueio de lições, regras de publicação/validação linguística), coordenação de transações e verificação de autorização contextual.
- **Repositórios (`repository.go`):** execução de SQL parametrizado via `pgx/v5`, mapeamento de linhas para structs de domínio e tradução de erros do PostgreSQL (ex.: `pgx.ErrNoRows`, violação de chave única) para erros de domínio tipados.
- **Injeção de Dependências:** manual e explícita via construtores (`NewService(repo, ...)`, `NewHandler(svc)`) em `cmd/api/main.go`. Interfaces pequenas definidas no pacote consumidor para facilitar mocks em testes unitários.

### 2.4 Validação, Middlewares, Observabilidade e Erros
- **Validação:** funções explícitas de validação por DTO (ou `go-playground/validator/v10` apenas se o volume de structs justificar) retornando lista de `{ field, message }` compatível com RFC 7807.
- **Cadeia de Middlewares:** `RequestID` -> `RealIP` -> `StructuredLogger (slog)` -> `Recoverer` -> `Timeout` -> `SecurityHeaders` -> `CORS` -> `RateLimit` -> `Authenticate` (rotas protegidas) -> `RequireRole` (rotas admin).
- **Observabilidade:** `log/slog` em JSON contendo `request_id`, `method`, `path`, `status`, `duration_ms` e `user_id` (quando autenticado). Proibido logar cabeçalhos `Authorization`, cookies, senhas ou dados pessoais sensíveis.
- **Erros:** erros de domínio sentinela (`ErrNotFound`, `ErrForbidden`, `ErrConflict`, `ErrValidation`) mapeados centralmente para `application/problem+json` (RFC 7807), sem vazar stack traces ou detalhes internos de SQL ao cliente.
- **Graceful Shutdown:** captura de `SIGINT`/`SIGTERM` com `srv.Shutdown(ctx)` encerrando requisições em voo e fechando `pgxpool` de forma limpa.

## 3. Alternativas Avaliadas

| Alternativa | Avaliação | Motivo da Decisão |
|---|---|---|
| **`net/http` + `chi/v5` (Escolhida)** | Mínima dependência, compatível com stdlib, excelente ergonomia de middlewares/grupos | Melhor equilíbrio entre simplicidade, controle e manutenibilidade. |
| Apenas `net/http` (Go 1.22+ ServeMux) | Zero dependências, mas exige código boilerplate para grupos de middleware, CORS e sub-roteadores | Viável, porém `chi/v5` reduz código repetitivo mantendo 100% de compatibilidade com `net/http`. |
| Gin / Echo / Fiber | Frameworks opinativos com contexto próprio (`gin.Context`, `fasthttp` no Fiber) | Introduzem acoplamento proprietário desnecessário; Fiber não usa `net/http` padrão. |
| ORM (GORM / Ent) | Reduz SQL manual inicial, mas oculta queries, dificulta transações complexas e aumenta dependências | Rejeitado em favor de `pgx/v5` + SQL explícito. |

## 4. Consequências

- **Positivas:** código previsível, rápido para compilar e testar (`go test -race ./...`), binário único leve em container Docker e baixa dívida de dependências.
- **Trade-offs:** requer disciplina da equipe para manter os pacotes de domínio pequenos e sincronizados com `backend/api/openapi.yaml`.
