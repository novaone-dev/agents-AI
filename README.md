AgentEye V1 — private beta
AgentEye is a small HTTP API that fetches supported public HTML/XHTML pages and returns cleaned text and basic structure as JSON. It applies simple quality checks and provides explicit failure reasons.
Run locally
$env:AGENTEYE_API_KEY = "replace-with-a-long-random-secret"
$env:PORT = "8080"
go run ./cmd/agenteye
Open http://localhost:8080/, http://localhost:8080/docs, or http://localhost:8080/openapi.json.
Environment variables
Variable	Default	Behavior
AGENTEYE_API_KEY	required	Single accepted API key.
AGENTEYE_API_KEYS	unset	Optional comma-, semicolon-, or newline-separated list of manually issued beta keys. Takes precedence over AGENTEYE_API_KEY.
PORT	8080	HTTP listen port.
HTTP_TIMEOUT_SECONDS	3	Per-fetch HTTP timeout, capped at 5 seconds.
MAX_BODY_BYTES	5242880	Maximum fetched response body; defaults to 5 MiB and is configurable from 64 KiB to 10 MiB.
MAX_CONCURRENT_EXTRACTIONS	8	Per-process in-flight cap; capped at 64. Saturation returns HTTP 503 service_busy.
API
POST /v1/extract

Headers:
X-API-Key: your-key
Content-Type: application/json
Body:
{"url":"https://example.com"}
The response contract and supported error codes are documented at /docs; the machine-readable OpenAPI 3.1 document is at /openapi.json.
Important product status
- billable:true means the current extraction passed the quality gate. It is not a payment confirmation.
- charged is always false and billing_status is not_configured. No payment provider, subscription, or card charging is implemented.
- There is no customer database, self-service account or API-key portal, per-customer monthly quota, requests-per-minute limit, durable usage ledger, or uptime SLA.
- The concurrency cap is in-memory per instance. It is overload protection, not a billing quota, and resets on process restart.
- API keys are provisioned manually using environment secrets. There is no individual key revocation API; rotate keys by changing secrets and redeploying.
- Extracted page content is processed in memory and returned; the application has no content database or persistent request-history store. Application logs omit target URLs and API keys. Hosting-provider logs remain subject to that provider’s policies.
Supported scope and limitations
- Only public HTTP/HTTPS URLs returning HTML or XHTML are supported.
- JavaScript is not executed. No headless browser, login, cookies, session management, CAPTCHA solving, paywall bypass, or anti-bot bypass is provided.
- Private, loopback, link-local, multicast, and listed special-use destination IPs are blocked, including redirect destinations.
- Maximum 5 redirects, 16 KiB request body, 6-second overall extraction context deadline, 12,000 output text characters, 15 headings, and 25 links.
- The quality gate requires at least 80 text characters and 15 words. The navigation-only heuristic is applied to shorter text pages.
- Some public websites can still reject automated requests or return content that does not pass the quality gate. No universal extraction guarantee is made.
Test
go test -count=1 ./...
go vet ./...
go build ./...