#!/usr/bin/env bash
set -euo pipefail

# ==============================================================================
# Sinaliza — Script de gerenciamento local (Docker + Backend Go + Frontend Next.js)
# Uso: ./sinaliza.sh <comando>
# ==============================================================================

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BACKEND_DIR="$ROOT_DIR/backend"
RUN_DIR="$ROOT_DIR/.sinaliza"

API_PID_FILE="$RUN_DIR/api.pid"
WEB_PID_FILE="$RUN_DIR/web.pid"
API_PORT_FILE="$RUN_DIR/api.port"
WEB_PORT_FILE="$RUN_DIR/web.port"
API_LOG_FILE="$RUN_DIR/api.log"
WEB_LOG_FILE="$RUN_DIR/web.log"
API_BIN="$RUN_DIR/sinaliza-api"

DEFAULT_API_PORT="${API_PORT:-8080}"
DEFAULT_WEB_PORT="${WEB_PORT:-3000}"

# Cores (desativa se não for TTY)
if [ -t 1 ]; then
  C_RESET='\033[0m'
  C_GREEN='\033[0;32m'
  C_YELLOW='\033[1;33m'
  C_RED='\033[0;31m'
  C_BLUE='\033[0;34m'
  C_BOLD='\033[1m'
else
  C_RESET='' C_GREEN='' C_YELLOW='' C_RED='' C_BLUE='' C_BOLD=''
fi

info()  { echo -e "${C_BLUE}[sinaliza]${C_RESET} $*"; }
ok()    { echo -e "${C_GREEN}[ok]${C_RESET} $*"; }
warn()  { echo -e "${C_YELLOW}[aviso]${C_RESET} $*"; }
err()   { echo -e "${C_RED}[erro]${C_RESET} $*" >&2; }

ensure_run_dir() {
  mkdir -p "$RUN_DIR"
}

check_deps() {
  local missing=0
  for cmd in docker go node npm curl; do
    if ! command -v "$cmd" >/dev/null 2>&1; then
      err "Dependência obrigatória não encontrada: $cmd"
      missing=1
    fi
  done
  if ! docker compose version >/dev/null 2>&1; then
    err "Plugin 'docker compose' não encontrado."
    missing=1
  fi
  if [ "$missing" -ne 0 ]; then
    exit 1
  fi
}

is_pid_running() {
  local pid_file="$1"
  if [ -f "$pid_file" ]; then
    local pid
    pid="$(cat "$pid_file" 2>/dev/null || true)"
    if [ -n "$pid" ] && kill -0 "$pid" 2>/dev/null; then
      return 0
    fi
  fi
  return 1
}

is_port_busy() {
  local port="$1"
  if command -v ss >/dev/null 2>&1; then
    ss -tln 2>/dev/null | grep -qE "[:.]${port}[[:space:]]"
  elif command -v lsof >/dev/null 2>&1; then
    lsof -iTCP:"$port" -sTCP:LISTEN -t >/dev/null 2>&1
  else
    (echo >/dev/tcp/127.0.0.1/"$port") >/dev/null 2>&1
  fi
}

find_free_port() {
  local port="$1"
  local label="$2"
  local original="$port"
  while is_port_busy "$port"; do
    port=$((port + 1))
  done
  if [ "$port" -ne "$original" ]; then
    warn "Porta $original ($label) já está em uso; usando porta $port automaticamente." >&2
  fi
  echo "$port"
}

setup_env_files() {
  if [ ! -f "$BACKEND_DIR/.env" ]; then
    cp "$BACKEND_DIR/.env.example" "$BACKEND_DIR/.env"
    info "Criado backend/.env a partir de backend/.env.example"
  fi
  if [ ! -f "$ROOT_DIR/.env.local" ]; then
    cp "$ROOT_DIR/.env.example" "$ROOT_DIR/.env.local"
    info "Criado .env.local a partir de .env.example"
  fi
}

wait_for_postgres() {
  info "Aguardando PostgreSQL (sinaliza-postgres) ficar saudável..."
  local tries=0
  while [ "$tries" -lt 30 ]; do
    if docker exec sinaliza-postgres pg_isready -U "${POSTGRES_USER:-sinaliza}" -d "${POSTGRES_DB:-sinaliza}" >/dev/null 2>&1; then
      ok "PostgreSQL pronto."
      return 0
    fi
    tries=$((tries + 1))
    sleep 1
  done
  err "PostgreSQL não respondeu dentro do tempo limite."
  return 1
}

run_migrations() {
  info "Aplicando migrations SQL em backend/migrations/..."
  local f
  for f in "$BACKEND_DIR"/migrations/*.up.sql; do
    [ -e "$f" ] || continue
    docker exec -i sinaliza-postgres psql -v ON_ERROR_STOP=1 -U "${POSTGRES_USER:-sinaliza}" -d "${POSTGRES_DB:-sinaliza}" < "$f" >/dev/null
  done
  ok "Migrations aplicadas."
}

start_infra() {
  info "Subindo PostgreSQL 16..."
  (cd "$ROOT_DIR" && docker compose up -d postgres)
  wait_for_postgres
  run_migrations

  info "Tentando subir MinIO (armazenamento S3 local opcional)..."
  if ! (cd "$ROOT_DIR" && docker compose up -d minio >/dev/null 2>&1); then
    warn "MinIO não pôde ser iniciado (opcional para testes locais de API/Web; continuando apenas com PostgreSQL)."
  else
    ok "MinIO pronto."
  fi
}

start_api() {
  if is_pid_running "$API_PID_FILE"; then
    local existing_port
    existing_port="$(cat "$API_PORT_FILE" 2>/dev/null || echo "$DEFAULT_API_PORT")"
    ok "Backend Go já está rodando (PID $(cat "$API_PID_FILE"), porta $existing_port)."
    return 0
  fi

  local api_port
  api_port="$(find_free_port "$DEFAULT_API_PORT" "Backend Go")"
  echo "$api_port" > "$API_PORT_FILE"

  info "Compilando Backend Go..."
  (cd "$BACKEND_DIR" && go build -o "$API_BIN" ./cmd/api)

  local web_port="$DEFAULT_WEB_PORT"
  if [ -f "$WEB_PORT_FILE" ]; then
    web_port="$(cat "$WEB_PORT_FILE")"
  fi

  info "Iniciando Backend Go na porta $api_port..."
  (
    cd "$BACKEND_DIR"
    set -a
    # shellcheck disable=SC1091
    source "$BACKEND_DIR/.env"
    set +a
    export PORT="$api_port"
    export CORS_ALLOWED_ORIGINS="http://localhost:${web_port},http://127.0.0.1:${web_port},http://localhost:3000"
    nohup "$API_BIN" >"$API_LOG_FILE" 2>&1 &
    echo $! > "$API_PID_FILE"
  )

  local tries=0
  while [ "$tries" -lt 25 ]; do
    if curl -fsS "http://127.0.0.1:${api_port}/healthz" >/dev/null 2>&1; then
      ok "Backend Go pronto em http://localhost:${api_port} (PID $(cat "$API_PID_FILE"))"
      return 0
    fi
    if ! is_pid_running "$API_PID_FILE"; then
      err "Backend Go encerrou inesperadamente. Últimas linhas do log:"
      tail -n 25 "$API_LOG_FILE" >&2 || true
      return 1
    fi
    tries=$((tries + 1))
    sleep 1
  done

  err "Backend Go não respondeu em /healthz. Verifique $API_LOG_FILE."
  return 1
}

start_web() {
  if is_pid_running "$WEB_PID_FILE"; then
    local existing_port
    existing_port="$(cat "$WEB_PORT_FILE" 2>/dev/null || echo "$DEFAULT_WEB_PORT")"
    ok "Frontend Next.js já está rodando (PID $(cat "$WEB_PID_FILE"), porta $existing_port)."
    return 0
  fi

  if [ ! -d "$ROOT_DIR/node_modules" ]; then
    info "Instalando dependências do Frontend (npm ci)..."
    (cd "$ROOT_DIR" && npm ci)
  fi

  local web_port
  web_port="$(find_free_port "$DEFAULT_WEB_PORT" "Frontend Next.js")"
  echo "$web_port" > "$WEB_PORT_FILE"

  local api_port
  api_port="$(cat "$API_PORT_FILE" 2>/dev/null || echo "$DEFAULT_API_PORT")"

  info "Iniciando Frontend Next.js na porta $web_port (API: http://localhost:${api_port})..."
  (
    cd "$ROOT_DIR"
    export NEXT_PUBLIC_API_BASE_URL="http://localhost:${api_port}"
    export NEXT_PUBLIC_APP_URL="http://localhost:${web_port}"
    nohup "$ROOT_DIR/node_modules/.bin/next" dev -p "$web_port" >"$WEB_LOG_FILE" 2>&1 &
    echo $! > "$WEB_PID_FILE"
  )

  local tries=0
  while [ "$tries" -lt 40 ]; do
    if curl -fsS -o /dev/null "http://127.0.0.1:${web_port}" 2>/dev/null; then
      ok "Frontend Next.js pronto em http://localhost:${web_port} (PID $(cat "$WEB_PID_FILE"))"
      return 0
    fi
    if ! is_pid_running "$WEB_PID_FILE"; then
      err "Frontend Next.js encerrou inesperadamente. Últimas linhas do log:"
      tail -n 25 "$WEB_LOG_FILE" >&2 || true
      return 1
    fi
    tries=$((tries + 1))
    sleep 1
  done

  err "Frontend Next.js não respondeu dentro do tempo limite. Verifique $WEB_LOG_FILE."
  return 1
}

stop_process() {
  local pid_file="$1"
  local name="$2"
  if [ ! -f "$pid_file" ]; then
    return 0
  fi

  local pid
  pid="$(cat "$pid_file" 2>/dev/null || true)"
  if [ -n "$pid" ] && kill -0 "$pid" 2>/dev/null; then
    info "Encerrando $name (PID $pid)..."
    # Encerra eventuais filhos (ex.: trabalhadores do Next.js) e o processo principal
    pkill -TERM -P "$pid" 2>/dev/null || true
    kill -TERM "$pid" 2>/dev/null || true
    local tries=0
    while kill -0 "$pid" 2>/dev/null && [ "$tries" -lt 10 ]; do
      tries=$((tries + 1))
      sleep 1
    done
    if kill -0 "$pid" 2>/dev/null; then
      pkill -KILL -P "$pid" 2>/dev/null || true
      kill -KILL "$pid" 2>/dev/null || true
    fi
    ok "$name encerrado."
  fi
  rm -f "$pid_file"
}

cmd_up() {
  check_deps
  ensure_run_dir
  setup_env_files
  start_infra
  start_api
  start_web

  local api_port web_port
  api_port="$(cat "$API_PORT_FILE" 2>/dev/null || echo "$DEFAULT_API_PORT")"
  web_port="$(cat "$WEB_PORT_FILE" 2>/dev/null || echo "$DEFAULT_WEB_PORT")"

  echo ""
  echo -e "${C_BOLD}=== Sinaliza rodando localmente ===${C_RESET}"
  echo -e "  Frontend (Next.js): ${C_GREEN}http://localhost:${web_port}${C_RESET}"
  echo -e "  Backend  (Go API):  ${C_GREEN}http://localhost:${api_port}${C_RESET}  (/healthz, /readyz)"
  echo -e "  MinIO Console:      ${C_GREEN}http://localhost:${MINIO_CONSOLE_PORT:-9001}${C_RESET}"
  echo -e "  PostgreSQL:         ${C_GREEN}localhost:${POSTGRES_PORT:-5432}${C_RESET} (db: ${POSTGRES_DB:-sinaliza})"
  echo ""
  echo "Comandos úteis:"
  echo "  ./sinaliza.sh status       Ver estado dos serviços"
  echo "  ./sinaliza.sh logs all     Acompanhar logs em tempo real"
  echo "  ./sinaliza.sh down         Derrubar tudo com segurança"
}

cmd_down() {
  stop_process "$WEB_PID_FILE" "Frontend Next.js"
  stop_process "$API_PID_FILE" "Backend Go"
  rm -f "$API_PORT_FILE" "$WEB_PORT_FILE"

  info "Derrubando containers Docker..."
  (cd "$ROOT_DIR" && docker compose --profile full down)
  ok "Ambiente Sinaliza derrubado."
}

cmd_clean() {
  stop_process "$WEB_PID_FILE" "Frontend Next.js"
  stop_process "$API_PID_FILE" "Backend Go"

  info "Derrubando containers e removendo volumes Docker (-v)..."
  (cd "$ROOT_DIR" && docker compose --profile full down -v)
  rm -rf "$RUN_DIR"
  ok "Ambiente e volumes locais limpos."
}

cmd_status() {
  echo -e "${C_BOLD}=== Status do Sinaliza ===${C_RESET}"

  if is_pid_running "$API_PID_FILE"; then
    local api_port
    api_port="$(cat "$API_PORT_FILE" 2>/dev/null || echo "$DEFAULT_API_PORT")"
    local health="sem resposta"
    if curl -fsS "http://127.0.0.1:${api_port}/healthz" >/dev/null 2>&1; then
      health="saudável"
    fi
    echo -e "  Backend Go:       ${C_GREEN}ATIVO${C_RESET} (PID $(cat "$API_PID_FILE"), http://localhost:${api_port}, $health)"
  else
    echo -e "  Backend Go:       ${C_RED}PARADO${C_RESET}"
  fi

  if is_pid_running "$WEB_PID_FILE"; then
    local web_port
    web_port="$(cat "$WEB_PORT_FILE" 2>/dev/null || echo "$DEFAULT_WEB_PORT")"
    echo -e "  Frontend Next.js: ${C_GREEN}ATIVO${C_RESET} (PID $(cat "$WEB_PID_FILE"), http://localhost:${web_port})"
  else
    echo -e "  Frontend Next.js: ${C_RED}PARADO${C_RESET}"
  fi

  echo ""
  echo "Containers Docker:"
  (cd "$ROOT_DIR" && docker compose ps)
}

cmd_logs() {
  local target="${1:-all}"
  case "$target" in
    api)
      [ -f "$API_LOG_FILE" ] || { err "Log do backend ainda não existe ($API_LOG_FILE)."; exit 1; }
      tail -n 100 -f "$API_LOG_FILE"
      ;;
    web)
      [ -f "$WEB_LOG_FILE" ] || { err "Log do frontend ainda não existe ($WEB_LOG_FILE)."; exit 1; }
      tail -n 100 -f "$WEB_LOG_FILE"
      ;;
    db|infra)
      (cd "$ROOT_DIR" && docker compose logs -f postgres minio)
      ;;
    all)
      ensure_run_dir
      touch "$API_LOG_FILE" "$WEB_LOG_FILE"
      tail -n 50 -f "$API_LOG_FILE" "$WEB_LOG_FILE"
      ;;
    *)
      err "Alvo de log inválido: '$target'. Use: api | web | db | all"
      exit 1
      ;;
  esac
}

cmd_test() {
  info "Executando testes do Backend Go (go test -race ./...)..."
  (cd "$BACKEND_DIR" && go test -race ./...)
  ok "Backend Go aprovado."

  info "Verificando tipagem e lint do Frontend Next.js..."
  (cd "$ROOT_DIR" && npx tsc --noEmit && npm run lint)
  ok "Frontend Next.js aprovado."
}

cmd_help() {
  cat <<EOF
Sinaliza — Script de desenvolvimento local

Uso: ./sinaliza.sh <comando>

Comandos:
  up | start       Sobe PostgreSQL, MinIO, aplica migrations, inicia Backend Go e Frontend Next.js
  down | stop      Encerra Frontend, Backend e derruba containers Docker (preserva dados do banco)
  restart          Executa 'down' seguido de 'up'
  clean            Derruba tudo e apaga volumes do Docker (-v) e arquivos temporários (.sinaliza/)
  status           Mostra estado de Backend, Frontend e containers
  logs [alvo]      Acompanha logs em tempo real (alvos: api | web | db | all)
  migrate          Aplica apenas as migrations SQL no PostgreSQL em execução
  test             Executa testes Go (-race), tsc --noEmit e lint do Next.js
  help             Exibe esta ajuda

Variáveis opcionais:
  API_PORT=8081 ./sinaliza.sh up     Força porta específica para o Backend Go (padrão: 8080, com fallback automático se ocupada)
  WEB_PORT=3001 ./sinaliza.sh up     Força porta específica para o Frontend Next.js (padrão: 3000, com fallback automático se ocupada)
EOF
}

ACTION="${1:-help}"
shift || true

case "$ACTION" in
  up|start)
    cmd_up
    ;;
  down|stop)
    cmd_down
    ;;
  restart)
    cmd_down
    cmd_up
    ;;
  clean)
    cmd_clean
    ;;
  status)
    cmd_status
    ;;
  logs)
    cmd_logs "${1:-all}"
    ;;
  migrate)
    wait_for_postgres
    run_migrations
    ;;
  test)
    cmd_test
    ;;
  help|-h|--help)
    cmd_help
    ;;
  *)
    err "Comando desconhecido: '$ACTION'"
    cmd_help
    exit 1
    ;;
esac
