# eco-marine-analytics-engine

A streaming analytics engine that computes reproducible aggregates with bounded windows.

## Domain

This repository implements marine operations behavior around vessels and port-event records.

## Run

```powershell
go run ./cmd/demo
```

## Validate

```powershell
gofmt -w .
go vet ./...
go test ./...
go build ./...
```

## Architecture

- Typed domain model
- Explicit validation and invariants
- Deterministic core logic
- Command-line demonstration
- Unit tests
- GitHub Actions CI
