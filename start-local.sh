#!/usr/bin/env bash
# F-Pay local development launcher.
# Starts PostgreSQL, the Go API, and the Next.js BFF/frontend.
# Local-only credentials: PostgreSQL user=root, password=root, database=fpay.

set -Eeuo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
DB_USER="root"
DB_PASS="root"
DB_NAME="fpay"
DB_URL="postgres://root:root@localhost:5432/fpay?sslmode=disable"
LOG_DIR="$ROOT/.run-logs"
BIN_DIR="$ROOT/bin"

BACKEND_PID=""
WEB_PID=""
HAS_DOCKER=0

log() { printf '\n[fpay] %s\n' "$*"; }
warn() { printf '[fpay] WARN: %s\n' "$*" >&2; }
die() { printf '[fpay] ERROR: %s\n' "$*" >&2; exit 1; }

need() {
  command -v "$1" >/dev/null 2>&1 || die "Required command not found: $1"
}

random_secret() {
  if command -v openssl >/dev/null 2>&1; then
    openssl rand -hex 32
  elif command -v python3 >/dev/null 2>&1; then
    python3 -c 'import secrets; print(secrets.token_hex(32))'
  else
    printf '%s-%s-%s' "$(date +%s)" "$RANDOM" "$RANDOM"
  fi
}

kill_tree() {
  local pid="$1"
  [[ -z "$pid" ]] && return 0
  pkill -TERM -P "$pid" 2>/dev/null || true
  kill -TERM "$pid" 2>/dev/null || true
  wait "$pid" 2>/dev/null || true
}

cleanup() {
  local code=$?
  trap - EXIT INT TERM
  log "Stopping frontend and backend processes..."
  [[ -n "$WEB_PID" ]] && kill_tree "$WEB_PID"
  [[ -n "$BACKEND_PID" ]] && kill_tree "$BACKEND_PID"
  log "Stopped app processes. PostgreSQL is left running."
  exit "$code"
}
trap cleanup EXIT INT TERM

compose() { docker compose -f "$ROOT/docker-compose.yml" "$@"; }

compose_running() {
  [[ "$HAS_DOCKER" -eq 1 ]] && [[ -n "$(compose ps -q postgres 2>/dev/null)" ]]
}

db_psql() {
  local database="$1"; shift
  if compose_running; then
    compose exec -T postgres psql -U "$DB_USER" -d "$database" -v ON_ERROR_STOP=1 "$@"
  else
    PGPASSWORD="$DB_PASS" psql -h localhost -p 5432 -U "$DB_USER" -d "$database" -v ON_ERROR_STOP=1 "$@"
  fi
}

postgres_psql() {
  if compose_running; then
    compose exec -T postgres psql -U postgres -d postgres -v ON_ERROR_STOP=1 "$@"
  else
    psql -U postgres -d postgres -v ON_ERROR_STOP=1 "$@"
  fi
}

postgres_ready() {
  if command -v pg_isready >/dev/null 2>&1; then
    pg_isready -h localhost -p 5432 -q >/dev/null 2>&1
  elif compose_running; then
    compose exec -T postgres pg_isready -U "$DB_USER" -q >/dev/null 2>&1
  else
    return 1
  fi
}

start_native_postgres() {
  need psql
  case "$(uname -s)" in
    MINGW*|MSYS*|CYGWIN*)
      log "Trying to start a local PostgreSQL Windows service..."
      local svc
      svc="$(powershell.exe -NoProfile -Command "Get-Service | Where-Object { \$_.Name -like '*postgres*' } | Select-Object -First 1 -ExpandProperty Name" 2>/dev/null | tr -d '\r')"
      if [[ -n "$svc" ]]; then
        net.exe start "$svc" >/dev/null 2>&1 || warn "Could not start service '$svc'. Start PostgreSQL manually."
      else
        warn "No PostgreSQL service found. Start PostgreSQL manually."
      fi
      ;;
    Darwin)
      if command -v brew >/dev/null 2>&1; then
        brew services start postgresql >/dev/null 2>&1 || \
          brew services start postgresql@16 >/dev/null 2>&1 || \
          warn "Could not start PostgreSQL via Homebrew."
      else
        warn "Homebrew not found. Start PostgreSQL manually."
      fi
      ;;
    Linux)
      if command -v pg_ctlcluster >/dev/null 2>&1 && command -v pg_lsclusters >/dev/null 2>&1; then
        local cluster
        cluster="$(pg_lsclusters -h | awk 'NR==1 {print $1" "$2}')"
        if [[ -n "$cluster" ]]; then
          pg_ctlcluster $cluster start 2>/dev/null || sudo pg_ctlcluster $cluster start 2>/dev/null || \
            warn "Could not start PostgreSQL cluster '$cluster'."
        fi
      elif command -v systemctl >/dev/null 2>&1; then
        sudo systemctl start postgresql 2>/dev/null || warn "Could not start PostgreSQL via systemctl."
      else
        warn "Start PostgreSQL manually."
      fi
      ;;
    *)
      warn "Unsupported platform for automatic PostgreSQL start. Start it manually."
      ;;
  esac
}

start_database() {
  if postgres_ready; then
    log "PostgreSQL is already running."
    return 0
  fi
  if [[ "$HAS_DOCKER" -eq 1 ]]; then
    log "Starting PostgreSQL with Docker Compose..."
    compose up -d postgres
  else
    log "Starting local PostgreSQL service..."
    start_native_postgres
  fi
  local i
  for i in $(seq 1 60); do
    postgres_ready && return 0
    sleep 1
  done
  die "PostgreSQL did not become ready on localhost:5432"
}

ensure_database() {
  log "Ensuring local role '$DB_USER' / '$DB_PASS' and database '$DB_NAME' exist..."
  if ! postgres_psql -tAc "SELECT 1 FROM pg_roles WHERE rolname='$DB_USER'" | grep -q 1; then
    postgres_psql -c "CREATE ROLE $DB_USER LOGIN PASSWORD '$DB_PASS' SUPERUSER;" || \
      die "Could not create role '$DB_USER'."
  fi
  # Enforce the documented local credentials even if the role already existed.
  postgres_psql -c "ALTER ROLE $DB_USER WITH LOGIN PASSWORD '$DB_PASS' SUPERUSER;" || \
    die "Could not set password for role '$DB_USER'."

  if ! postgres_psql -tAc "SELECT 1 FROM pg_database WHERE datname='$DB_NAME'" | grep -q 1; then
    postgres_psql -c "CREATE DATABASE $DB_NAME OWNER $DB_USER;" || die "Could not create database '$DB_NAME'."
  fi
  postgres_psql -c "ALTER DATABASE $DB_NAME OWNER TO $DB_USER;" || \
    die "Could not set owner of database '$DB_NAME'."
}

ensure_env_files() {
  mkdir -p "$LOG_DIR" "$BIN_DIR"

  if [[ ! -f "$ROOT/backend/.env" ]]; then
    local jwt admin_pass
    jwt="$(random_secret)"
    admin_pass="$(random_secret)"
    cat > "$ROOT/backend/.env" <<EOF
APP_ENV=development
HTTP_ADDR=:8080
DATABASE_URL=$DB_URL
JWT_SECRET=$jwt
JWT_TTL_MINUTES=480
BOOTSTRAP_ADMIN_EMAIL=admin@fpay.local
BOOTSTRAP_ADMIN_PASSWORD=$admin_pass
BOOTSTRAP_ADMIN_NAME=Platform Admin
CORS_ALLOWED_ORIGINS=http://localhost:3000
LOG_LEVEL=info
EOF
    printf '%s\n' "$admin_pass" > "$LOG_DIR/bootstrap-admin-password.txt"
    log "Created backend/.env with generated JWT_SECRET and bootstrap admin password."
  fi

  if [[ ! -f "$ROOT/web/.env.local" ]]; then
    local session_secret
    session_secret="$(random_secret)"
    cat > "$ROOT/web/.env.local" <<EOF
GO_API_BASE_URL=http://localhost:8080
SESSION_SECRET=$session_secret
APP_ENV=development
EOF
    log "Created web/.env.local with generated SESSION_SECRET."
  fi
}

http_ok() {
  local url="$1"
  if command -v curl >/dev/null 2>&1; then
    curl -fsS --max-time 3 "$url" >/dev/null 2>&1
  else
    node -e "fetch(process.argv[1]).then(r=>process.exit(r.ok?0:1)).catch(()=>process.exit(1))" "$url"
  fi
}

wait_for_http() {
  local name="$1" url="$2" timeout="$3" pid="$4" i
  log "Waiting for $name at $url..."
  for i in $(seq 1 "$timeout"); do
    if http_ok "$url"; then
      log "$name is ready."
      return 0
    fi
    if ! kill -0 "$pid" 2>/dev/null; then
      die "$name exited during startup. Check $LOG_DIR/${name,,}.log"
    fi
    sleep 1
  done
  die "$name did not become ready within ${timeout}s. Check $LOG_DIR/${name,,}.log"
}

main() {
  log "F-Pay local launcher"
  if command -v docker >/dev/null 2>&1 && docker compose version >/dev/null 2>&1; then
    HAS_DOCKER=1
  fi

  need go
  need node
  need npm

  ensure_env_files
  start_database
  ensure_database

  log "Building Go API..."
  (cd "$ROOT/backend" && go build -o "$BIN_DIR/fpay-api" ./cmd/api)

  # The launcher owns local database credentials; exported values override .env.
  export DATABASE_URL="$DB_URL"

  log "Starting backend..."
  (cd "$ROOT/backend" && "$BIN_DIR/fpay-api") > "$LOG_DIR/backend.log" 2>&1 &
  BACKEND_PID=$!

  if [[ ! -d "$ROOT/web/node_modules" ]]; then
    log "Installing web dependencies..."
    (cd "$ROOT/web" && npm install --no-audit --no-fund)
  fi

  log "Starting web app..."
  (cd "$ROOT/web" && npm run dev) > "$LOG_DIR/web.log" 2>&1 &
  WEB_PID=$!

  wait_for_http "backend" "http://localhost:8080/healthz" 90 "$BACKEND_PID"
  wait_for_http "web" "http://localhost:3000" 180 "$WEB_PID"

  local admin_pass="(see backend/.env)"
  [[ -f "$LOG_DIR/bootstrap-admin-password.txt" ]] && admin_pass="$(cat "$LOG_DIR/bootstrap-admin-password.txt")"

  cat <<EOF

[fpay] READY
  Web:      http://localhost:3000
  API:      http://localhost:8080/api/v1
  Health:   http://localhost:8080/healthz
  Login:    admin@fpay.local / $admin_pass
  Logs:     $LOG_DIR/backend.log
            $LOG_DIR/web.log
  Stop:     Press Ctrl+C (PostgreSQL is left running)
EOF

  wait "$BACKEND_PID" || true
}

main "$@"
