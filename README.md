# Rinha de Backend 2026 - Go

Fraud detection API for Rinha de Backend 2026.

## Local test without installing Go

This project can be built and tested through Docker:

```sh
# bash/zsh
docker run --rm -v "$PWD:/app" -w /app golang:1.24-alpine go test ./...

# PowerShell
docker run --rm -v "${PWD}:/app" -w /app golang:1.24-alpine go test ./...
```

## API

- `GET /ready`
- `POST /fraud-score`

The API expects the official resource files under `resources/`:

- `references.json.gz`
- `mcc_risk.json`
- `normalization.json`

For development, `resources/example-references.json` is used only by tests.
