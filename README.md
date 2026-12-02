# Sinaliza — Conectando Mundos pelas Mãos

Plataforma educacional visual-first, acessível e multi-curso dedicada ao ensino estruturado da **Língua Brasileira de Sinais (Libras)** (Lei Federal nº 10.436/2002 e Decreto nº 5.626/2005).

---

## 1. Visão Geral e Princípios

- **Foco absoluto em aprendizagem:** sem vidas limitantes, moedas, loja, rankings, ligas, mascotes, rede social ou emojis.
- **Rigor linguístico da Libras:** estruturado sobre os 5 parâmetros fonológicos (Configuração de Mão, Ponto de Articulação, Movimento, Orientação da Palma e Expressões Não Manuais), organização espacial, contexto comunicativo e variações regionais. Nenhum conteúdo não validado é publicado como material oficial.
- **Acessibilidade nativa (WCAG 2.2 AA):** 100% operável sem dependência de áudio, navegação completa por teclado, alto contraste e movimento reduzido configuráveis e persistidos.
- **Multi-curso:** inicia por Libras com estrutura preparada para múltiplos cursos.

---

## 2. Arquitetura

- **Frontend:** Next.js 15 (App Router), React 19, TypeScript estrito, Tailwind CSS e shadcn/ui (`src/`). Não acessa tabelas de negócio diretamente.
- **Backend de Negócio:** serviço independente em **Go** (`backend/`) usando `net/http`, `chi/v5`, `pgx/v5`, `log/slog`, rate limiting e erros padronizados RFC 7807.
- **Banco de Dados:** PostgreSQL 16 exclusivo do backend Go, com migrations SQL versionadas (`backend/migrations/`).
- **Contrato de API:** REST API JSON versionada em `/api/v1` documentada em [backend/api/openapi.yaml](./backend/api/openapi.yaml).
- **Identidade:** Supabase Auth exclusivamente para autenticação de identidade (`supabase.auth.*`), com validação criptográfica de JWT (JWKS/HS256) e controle de papéis (RBAC: `student`, `instructor`, `admin`) no backend Go.
- **Armazenamento Audiovisual:** solução compatível com S3 (MinIO local em Docker; Cloudflare R2 ou AWS S3 + CDN em produção).

---

## 3. Instalação e Desenvolvimento Local

### Pré-requisitos
- Node.js 20+ e npm
- Go 1.24+
- Docker e Docker Compose

### Passo a Passo Completo

1. **Clone o repositório:**
   ```bash
   git clone https://github.com/Rodrigueixon/projeto-aprender-libras.git
   cd projeto-aprender-libras
   ```

2. **Suba PostgreSQL 16 e MinIO via Docker:**
   ```bash
   docker compose up -d
   ```

3. **Aplique as migrations SQL versionadas no PostgreSQL:**
   ```bash
   for f in backend/migrations/*.up.sql; do
     docker exec -i sinaliza-postgres psql -v ON_ERROR_STOP=1 -U sinaliza -d sinaliza < "$f"
   done
   ```

4. **Configure e execute o Backend Go (`/api/v1`):**
   ```bash
   cd backend
   cp .env.example .env
   set -a && source .env && set +a
   go run ./cmd/api
   ```
   Verifique a saúde do backend:
   - `GET http://localhost:8080/healthz`
   - `GET http://localhost:8080/readyz`
   - `GET http://localhost:8080/api/v1/version`

5. **Configure e execute o Frontend Next.js (em outro terminal, na raiz do repositório):**
   ```bash
   cp .env.example .env.local
   # Preencha NEXT_PUBLIC_SUPABASE_URL e NEXT_PUBLIC_SUPABASE_ANON_KEY do seu projeto Supabase Auth
   npm ci
   npm run dev
   ```
   Acesse `http://localhost:3000`.

### Execução Completa em Containers (Opcional)
```bash
docker compose --profile full up --build
```

---

## 4. Rotas Principais da Aplicação

| Rota | Público / Acesso | Descrição |
|---|---|---|
| `/` | Público | Apresentação institucional e acesso ao catálogo |
| `/courses` e `/courses/[slug]` | Público / Auth | Catálogo multi-curso, objetivos, unidades e matrícula |
| `/login` e `/register` | Público | Autenticação real (Supabase Auth + Zod + React Hook Form) |
| `/learn` | Autenticado | Trilha de aprendizagem, "Continuar de onde parou" e alertas de revisão |
| `/lesson/[id]` | Autenticado | Player visual de vídeo em Libras, exercícios extensíveis e retomada real |
| `/dictionary` | Autenticado | Dicionário visual com busca, categoria, filtros CM/PA e ficha de validação |
| `/review` | Autenticado | Sessão de revisão espaçada (SM-2 transparente priorizando dificuldades) |
| `/progress` | Autenticado | Domínio real por unidade, sinais dominados, precisão recente e histórico |
| `/profile` | Autenticado | Dados pessoais, meta diária e preferências persistidas de acessibilidade |
| `/studio` | `instructor` / `admin` | Gestão de cursos, fluxo editorial (`rascunho -> em_revisao -> validado -> publicado -> arquivado`) e histórico |

---

## 5. Testes e Verificação de Qualidade

### Backend Go
```bash
cd backend
gofmt -l .
go vet ./...
DATABASE_URL="postgres://sinaliza:sinaliza_dev_password@localhost:5432/sinaliza?sslmode=disable" go test -race -v ./...
```

### Frontend Next.js
```bash
npx tsc --noEmit
npm run lint
npm run build
```

### Testes E2E (Playwright — CI/Staging)
Configuração pronta em `playwright.config.ts` e `e2e/smoke.spec.ts`.

---

## 6. Documentação Completa

- **Governança de Agentes e Fluxo:** [AGENTS.md](./AGENTS.md) e [docs/FLUXO_DE_TRABALHO_E_ORQUESTRACAO.md](./docs/FLUXO_DE_TRABALHO_E_ORQUESTRACAO.md)
- **Arquitetura e ADRs:**
  - [docs/architecture/ARCHITECTURE.md](./docs/architecture/ARCHITECTURE.md)
  - [docs/architecture/ADR-001-BACKEND-GO.md](./docs/architecture/ADR-001-BACKEND-GO.md)
  - [docs/architecture/ADR-002-AUTHENTICATION.md](./docs/architecture/ADR-002-AUTHENTICATION.md)
  - [docs/architecture/ADR-003-DATABASE.md](./docs/architecture/ADR-003-DATABASE.md)
  - [docs/architecture/ADR-004-MEDIA-STORAGE.md](./docs/architecture/ADR-004-MEDIA-STORAGE.md)
  - [docs/architecture/ADR-005-DEPLOYMENT.md](./docs/architecture/ADR-005-DEPLOYMENT.md)
  - [docs/architecture/API_CONTRACT.md](./docs/architecture/API_CONTRACT.md)
  - [docs/architecture/DATA_MODEL.md](./docs/architecture/DATA_MODEL.md)
  - [docs/architecture/PERMISSIONS.md](./docs/architecture/PERMISSIONS.md)
- **Produto:**
  - [docs/product/PRODUCT_SPECIFICATION.md](./docs/product/PRODUCT_SPECIFICATION.md)
  - [docs/product/USER_JOURNEYS.md](./docs/product/USER_JOURNEYS.md)
  - [docs/product/FUNCTIONAL_REQUIREMENTS.md](./docs/product/FUNCTIONAL_REQUIREMENTS.md)
  - [docs/product/NON_FUNCTIONAL_REQUIREMENTS.md](./docs/product/NON_FUNCTIONAL_REQUIREMENTS.md)
  - [docs/product/FEATURE_PRIORITIZATION.md](./docs/product/FEATURE_PRIORITIZATION.md)
- **Modelo Educacional e Libras:**
  - [docs/education/CURRICULUM.md](./docs/education/CURRICULUM.md)
  - [docs/education/LEARNING_METHODOLOGY.md](./docs/education/LEARNING_METHODOLOGY.md)
  - [docs/education/EXERCISE_TYPES.md](./docs/education/EXERCISE_TYPES.md)
  - [docs/education/CONTENT_VALIDATION.md](./docs/education/CONTENT_VALIDATION.md)
  - [docs/education/SPACED_REPETITION_ALGORITHM.md](./docs/education/SPACED_REPETITION_ALGORITHM.md)
- **Qualidade, Segurança e Operação:**
  - [docs/quality/FINAL_QUALITY_AUDIT.md](./docs/quality/FINAL_QUALITY_AUDIT.md)
  - [docs/operations/DEPLOYMENT_AND_ENVIRONMENTS.md](./docs/operations/DEPLOYMENT_AND_ENVIRONMENTS.md)
  - [docs/AUDITORIA_INICIAL_E_ROADMAP.md](./docs/AUDITORIA_INICIAL_E_ROADMAP.md)

---

## 7. Licença e Finalidade Acadêmica

Projeto desenvolvido para fins educacionais e acadêmicos no curso de Ciência da Computação, dedicado ao ensino acessível e respeitoso da Língua Brasileira de Sinais (Libras).
