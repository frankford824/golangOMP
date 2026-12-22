# Yongbo Workflow Backend

Go backend for the Yongbo workflow system. The service exposes V1 workflow,
task, asset, ERP, notification, search, report, identity, and admin APIs.

## Current Authority

For shared APIs, check the mounts and their enabling conditions in
`transport/http.go` and `cmd/server`, the fields in [OpenAPI](docs/api/openapi.yaml)
and the [architecture index](docs/V1_BACKEND_SOURCE_OF_TRUTH.md).
The OA extension uses `cmd/oa-extension`, `NewOAExtensionRouter` and the modules
under `internal/oa/`. Its [OA contract](docs/api/oa-openapi.yaml) covers `/oa-api/*`.
Native `/v1/*` calls from OA follow the shared contract.

Generated frontend API notes live under `docs/frontend/` and are downstream of
OpenAPI. Historical material under `docs/archive/`, `docs/iterations/`, and
`prompts/` is evidence only unless restated in the V1 authority files.

## Tech Stack

- Go `1.24`
- Gin HTTP router
- MySQL
- Redis
- OpenAPI 3 validation with `kin-openapi`
- Zap structured logging

## Repository Layout

```text
cmd/server/            Canonical production MAIN entrypoint
cmd/api/               Deprecated compatibility entrypoint
cmd/tools/             Maintenance and validation tools
config/                Runtime configuration loaders and JSON config files
db/                    Database migration files
domain/                Domain models, errors, and shared contract types
repo/mysql/            MySQL repository layer
service/               Business services and workflow orchestration
transport/             HTTP router, handlers, middleware, and WebSocket code
workers/               Background workers
docs/api/openapi.yaml  API contract
docs/frontend/         Generated frontend-facing API docs
tools/contract_audit/  Route/OpenAPI drift audit tool
scripts/agent-check.sh Consolidated verification gate
deploy/                Deployment environment templates
```

## Configuration

The server reads configuration from environment variables. Start from the
templates in `deploy/` and keep real secrets out of git:

- `deploy/main.env.example`
- `deploy/bridge.env.example`
- `deploy/deploy.env.example`

Core variables include:

- `SERVER_PORT`
- `MYSQL_DSN`
- `REDIS_ADDR`
- `REDIS_PASSWORD`
- `REDIS_DB`
- `AUTH_SETTINGS_FILE`
- `AUTH_ALLOW_INSECURE_BOOTSTRAP_CREDENTIALS` (keep `false` outside isolated local bootstrap/test runs)
- `FRONTEND_ACCESS_SETTINGS_FILE`
- `AGENT_API_TOKEN` (required by `/v1/agent/*` machine clients via `X-Agent-Token` or `Authorization: Bearer`)
- `ASSET_SYNC_API_TOKEN` (required by the read-only finalized manifest/download-ticket machine APIs via `X-Asset-Sync-Token` or `Authorization: Bearer`; unset fails closed)
- `WS_ALLOWED_ORIGINS` (only needed for cross-origin WebSocket clients; same host is allowed by default)
- `ERP_BRIDGE_BASE_URL`
- `UPLOAD_SERVICE_*`

`config/auth_identity.json` is allowed to omit `password` for existing
config-managed administrators. In that mode startup synchronizes organization,
role, and status metadata without resetting the existing password hash. A real
password is still required when bootstrapping a brand-new config-managed
administrator.

## Run Locally

Install Go `1.24`, MySQL, and Redis. Then export the required environment
variables and run the canonical server entrypoint:

```bash
go run ./cmd/server
```

The compatibility entrypoint remains available but should not be used for new
production work:

```bash
go run ./cmd/api
```

## Validation

Start with the tests that exercise the change. See [AGENTS.md](AGENTS.md)
for when to broaden coverage. The full backend check runs Go vet, build and
tests, a static migration check, then shared OpenAPI and drift checks.

```bash
./scripts/agent-check.sh
```

For a quick check of the shared contract and route coverage:

```bash
go run ./cmd/tools/openapi-validate docs/api/openapi.yaml
go run ./tools/contract_audit \
  --transport transport/http.go \
  --handlers transport/handler \
  --domain domain \
  --openapi docs/api/openapi.yaml \
  --output tmp/agent_check_audit.json \
  --fail-on-drift true
```

## Frontend API Docs

When the shared OpenAPI changes, regenerate the frontend notes and TypeScript
types together. From the repository root run

```bash
python3 scripts/docs/generate_frontend_docs.py
(cd vue && npm run gen:api-types && npm run gen:api-types:check)
```

## Development Rules

- Keep route changes and OpenAPI contract changes in the same logical change.
- Do not edit `db/migrations/**` without an explicit migration decision.
- Do not commit real credentials, production tokens, or local `.env` files.
- Prefer one logical change per commit.
- Use `AGENTS.md` for the full agent and governance workflow.
