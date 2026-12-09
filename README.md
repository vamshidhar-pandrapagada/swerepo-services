# swerepo-services

What swerepo-services does, in one or two sentences.

## Install

```bash
uv sync --directory services/cron-service
(cd services/harness-service && cargo build --workspace --locked)
(cd services/sidecar-service && go mod download)
uv sync --directory services/orchestrator
```

## Test

```bash
uv run --directory services/cron-service pytest
(cd services/harness-service && cargo test --workspace --locked)
(cd services/sidecar-service && go test ./...)
uv run --directory services/orchestrator pytest
uv run --directory services/cron-service ruff check .
uv run --directory services/cron-service ruff format --check .
(cd services/harness-service && cargo fmt --all --check)
(cd services/harness-service && cargo clippy --workspace --all-targets --locked -- -D warnings)
(cd services/sidecar-service && gofmt -l .)
(cd services/sidecar-service && golangci-lint run)
uv run --directory services/orchestrator ruff check .
uv run --directory services/orchestrator ruff format --check .
```

## Contributing

Changes go through branches and pull requests. See [CONTRIBUTING.md](CONTRIBUTING.md).
