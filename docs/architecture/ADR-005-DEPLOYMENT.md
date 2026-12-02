# ADR-005 — Estratégia de Implantação, Hospedagem e Ambientes

- **Status:** Aprovado
- **Data:** 2026-12-01
- **Responsáveis:** `sinaliza-software-architect`, `sinaliza-frontend-engineer`, `sinaliza-backend-data-engineer`, `sinaliza-security-privacy-engineer`

---

## 1. Contexto

Atualmente, `next.config.ts` configura `output: "export"`, `basePath: "/projeto-aprender-libras"` e `trailingSlash: true` para publicação estática no GitHub Pages (`.github/workflows/deploy.yml`). Essa configuração apresenta incompatibilidades graves para a plataforma real:
1. Impede o uso de `src/middleware.ts` e `@supabase/ssr` (cookies `HttpOnly` de sessão).
2. Exige `generateStaticParams()` para rotas dinâmicas como `/lesson/[id]`, tornando impossível adicionar novos cursos ou lições no banco sem recompilar e republicar o frontend inteiro.
3. Não suporta cabeçalhos HTTP de segurança customizados (`CSP`, `X-Frame-Options`, `Strict-Transport-Security`).

## 2. Decisão

Substituir a estratégia de exportação estática no GitHub Pages por uma arquitetura de implantação com **serviços independentes**, containers Docker padronizados e ambientes isolados (`local`, `staging`, `production`):

### 2.1 Revisão do Next.js (`next.config.ts`)
- Remover `output: "export"`, `basePath` específico de GitHub Pages e `trailingSlash: true` quando iniciar a fase de integração.
- Adotar `output: "standalone"` (para deploy em container Docker) ou deploy nativo em runtime compatível com Next.js (ex.: Vercel / Fly.io / Railway / VPS com Docker).
- Habilitar otimização de imagens para domínios confiáveis do Object Storage e configurar headers de segurança HTTP (`CSP`, `X-Frame-Options: DENY`, `X-Content-Type-Options: nosniff`, `Referrer-Policy`).

### 2.2 Topologia de Serviços Independentes

| Componente | Desenvolvimento Local | Staging / Produção (Recomendado) |
|---|---|---|
| **Frontend Next.js** | `npm run dev` (porta `3000`) | Container Docker (`output: standalone`) ou Vercel com HTTPS automático |
| **Backend API Go** | `go run ./cmd/api` ou Docker (porta `8080`) | Container Docker multi-stage (`scratch`/`distroless`) em Fly.io, Railway, Render ou VPS/Docker com proxy reverso TLS (Caddy/Nginx/Cloudflare) |
| **PostgreSQL 16** | Container `postgres:16-alpine` via `docker-compose.yml` | PostgreSQL gerenciado (Neon, Railway, RDS, Supabase DB isolado ou VPS com backups automatizados) com TLS obrigatório |
| **Armazenamento Audiovisual** | Container `minio/minio` via `docker-compose.yml` | Cloudflare R2 (ou AWS S3 + CloudFront) com HTTPS/CDN |
| **Identidade (Auth)** | Projeto Supabase Auth de desenvolvimento (ou GoTrue local) | Projeto Supabase Auth dedicado por ambiente (`staging` e `production` separados) |

### 2.3 HTTPS, Domínios e CORS
- Domínios sob a mesma raiz em produção para simplificar cookies seguros e CORS:
  - Frontend: `https://sinaliza.<dominio>`
  - API Go: `https://api.sinaliza.<dominio>`
  - Mídia CDN: `https://media.sinaliza.<dominio>`
- HTTPS/TLS 1.2+ obrigatório em 100% dos endpoints (`HSTS` habilitado em produção).
- `CORS_ALLOWED_ORIGINS` no Go configurado explicitamente por ambiente (sem wildcard `*`).

### 2.4 Variáveis de Ambiente (Separação Estrita)
- **Frontend (`.env.local` / painel de deploy):**
  - `NEXT_PUBLIC_API_BASE_URL`
  - `NEXT_PUBLIC_SUPABASE_URL`
  - `NEXT_PUBLIC_SUPABASE_ANON_KEY`
  - **Proibido no frontend:** `DATABASE_URL`, `SUPABASE_SERVICE_ROLE_KEY`, credenciais S3 ou `GEMINI_API_KEY`.
- **Backend Go (`backend/.env` em dev / secrets manager em prod):**
  - `APP_ENV` (`development` | `staging` | `production`)
  - `PORT` (padrão `8080`)
  - `DATABASE_URL`
  - `CORS_ALLOWED_ORIGINS`
  - `SUPABASE_JWKS_URL`, `SUPABASE_ISSUER`, `SUPABASE_AUDIENCE`
  - `SUPABASE_URL` e `SUPABASE_SERVICE_ROLE_KEY` (usada exclusivamente para exclusão de conta LGPD no Auth)
  - `S3_ENDPOINT`, `S3_REGION`, `S3_BUCKET`, `S3_ACCESS_KEY_ID`, `S3_SECRET_ACCESS_KEY`, `MEDIA_PUBLIC_BASE_URL`
- O serviço Go valida todas as variáveis obrigatórias na inicialização (`fail-fast`).

### 2.5 Logs, Monitoramento e Backups
- **Logs:** backend Go emite JSON estruturado em `stdout` via `log/slog` (coletado pela plataforma de containers); retenção mínima de 30 dias em produção; zero dados sensíveis em log.
- **Healthchecks:** `GET /api/v1/health` verificado continuamente pelo orquestrador de deploy.
- **Backups do PostgreSQL:**
  - Backups automatizados diários (`pg_dump` criptografado ou snapshots gerenciados com Point-in-Time Recovery — PITR), retenção mínima de 14 a 30 dias em armazenamento separado.
  - Teste periódico de restauração em ambiente `staging` antes de releases críticos.
- **CI/CD (GitHub Actions):**
  - Pipeline de PR obrigatório: `go vet ./...`, `go test -race ./...`, validação do `openapi.yaml`, `npx tsc --noEmit`, `npm run lint`, testes frontend e build.
  - Deploy automatizado apenas após aprovação da pipeline (substituindo o workflow atual de GitHub Pages na fase de integração).

## 3. Alternativas Avaliadas
- **Manter GitHub Pages (`output: "export"`) (rejeitada):** bloqueia rotas dinâmicas reais (`/lesson/[id]`, `/dictionary/[id]`), impede Middleware SSR de sessão e headers de segurança adequados.
- **Kubernetes completo desde o MVP (rejeitada):** complexidade operacional desproporcional ao tamanho atual da equipe e do tráfego.

## 4. Consequências
- **Positivas:** deploy reproduzível com Docker, suporte total a Next.js App Router, escalabilidade independente entre frontend e backend Go, segurança TLS ponta a ponta e backups confiáveis.
- **Trade-offs:** exige provisionar hospedagem com suporte a containers/Node (existem opções com baixo custo ou camadas gratuitas/acadêmicas em Fly.io, Railway, Render, Vercel + R2).
