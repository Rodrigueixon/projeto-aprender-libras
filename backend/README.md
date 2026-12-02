# Sinaliza Backend (Go)

Serviço REST API independente em Go (`net/http` + `chi/v5` + `pgx/v5`) responsável pelas regras de negócio, persistência em PostgreSQL e contratos OpenAPI (`/api/v1`) da plataforma Sinaliza.

## Pré-requisitos

- Go 1.24+ (validado com Go 1.27)
- Docker e Docker Compose (PostgreSQL 16 e MinIO locais)

## Como Executar Localmente

1. Na raiz do repositório, inicie PostgreSQL e MinIO:
   ```bash
   docker compose up -d
   ```

2. Configure o ambiente do backend:
   ```bash
   cd backend
   cp .env.example .env
   ```

3. Exporte as variáveis e inicie o servidor:
   ```bash
   set -a && source .env && set +a
   go run ./cmd/api
   ```

4. Verifique os endpoints iniciais:
   - `GET http://localhost:8080/healthz`
   - `GET http://localhost:8080/readyz`
   - `GET http://localhost:8080/api/v1/version`

## Testes Automatizados

- Testes unitários e HTTP (sem banco externo):
  ```bash
  go vet ./...
  go test -race ./...
  ```

- Testes incluindo integração real com PostgreSQL:
  ```bash
  DATABASE_URL="postgres://sinaliza:sinaliza_dev_password@localhost:5432/sinaliza?sslmode=disable" go test -race -v ./...
  ```

## Documentação da API

- Especificação OpenAPI 3.1: `api/openapi.yaml`
- Arquitetura e ADRs: `../docs/architecture/`
