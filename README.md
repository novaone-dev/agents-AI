# AgentEye V1

A deliberately small web extraction API. One endpoint, one job: turn accessible HTML pages into clean, structured JSON.

## Product promise

**Pay only for usable extraction results.** In this V1, `charged: true` means the response qualifies as billable. It does not collect money. Real payment collection and credit accounting must be connected before charging customers.

## Important limits

No service can reliably extract every website. This version does not defeat CAPTCHAs, logins, paywalls, bot challenges, or access controls. It uses direct HTTP only; JavaScript-heavy pages may return `js_required` or `insufficient_content`. Do not use it to bypass a site's access restrictions. A browser-rendering adapter can be added later for permitted pages.

## Run locally

1. Install Go 1.22 or newer.
2. Copy `.env.example` to `.env` and set a long random `AGENTEYE_API_KEY`.
3. Export the variables in your shell (Go does not automatically load `.env`).
4. Run:

```sh
go mod tidy
go test ./...
go run ./cmd/agenteye
```

## Request

```sh
curl -X POST http://localhost:8080/v1/extract \
  -H 'Content-Type: application/json' \
  -H 'X-API-Key: YOUR_SECRET_KEY' \
  -d '{"url":"https://example.com"}'
```

## Response

A successful response has `success: true`, `charged: true`, and `data.quality.usable: true`. An unsuccessful response always has `charged: false` and a stable `reason`.

`charged` is a billability flag only in V1. There is no payment provider, customer balance, persistent quota, or subscription system yet. Never describe this as a completed payment.

## Endpoints

- `GET /health` — health check
- `POST /v1/extract` — extract one URL

## V1 safety and operating limits

- HTTP and HTTPS only
- Rejects non-public destination IPs
- Revalidates and pins the resolved destination IP at connection time
- Rechecks every redirect destination at connection time
- Maximum response body: 5 MiB by default
- Request timeout: 12 seconds by default
- Maximum returned text: 12,000 Unicode characters
- No browser, proxy pool, CAPTCHA solving, login automation, or paywall bypass

## Before production

Add automated tests for SSRF and redirect cases, persistent usage accounting, request logging with sensitive data minimised, metrics, TLS termination, deployment health checks, and a real billing provider. Have the SSRF implementation independently security-reviewed before exposing it publicly.
