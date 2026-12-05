package main

import (
	"encoding/json"
	"html/template"
	"net/http"
	"strings"
)

type pageData struct {
	BaseURL string
}

func (s *server) landing(w http.ResponseWriter, r *http.Request) {
	renderHTML(w, r, landingHTML)
}

func (s *server) docs(w http.ResponseWriter, r *http.Request) {
	renderHTML(w, r, docsHTML)
}

func (s *server) openAPI(w http.ResponseWriter, r *http.Request) {
	var spec any
	if err := json.Unmarshal([]byte(openAPIDocument), &spec); err != nil {
		http.Error(w, "OpenAPI document unavailable", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, spec)
}

func renderHTML(w http.ResponseWriter, r *http.Request, source string) {
	page, err := template.New("page").Parse(source)
	if err != nil {
		http.Error(w, "Page unavailable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=300")
	if err := page.Execute(w, pageData{BaseURL: publicBaseURL(r)}); err != nil {
		// The response may already be partially written; do not expose internal errors.
		return
	}
}

func publicBaseURL(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
		scheme = "https"
	}
	return scheme + "://" + r.Host
}

const landingHTML = `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <meta name="description" content="AgentEye turns supported web pages into structured, quality-checked JSON for AI agents and developer workflows.">
  <title>AgentEye — Clean web content for AI agents</title>
  <style>
    :root{color-scheme:dark;--bg:#090b10;--panel:#111621;--panel2:#151c29;--line:#273143;--text:#edf2f8;--muted:#a6b1c2;--accent:#8ab4ff;--green:#8bd5b0;--max:1120px}
    *{box-sizing:border-box}body{margin:0;background:radial-gradient(ellipse at 10% 0%,#18243a 0,transparent 38%),var(--bg);color:var(--text);font:16px/1.65 Inter,ui-sans-serif,system-ui,-apple-system,BlinkMacSystemFont,"Segoe UI",sans-serif}
    a{color:var(--accent);text-decoration:none}a:hover{text-decoration:underline}.wrap{max-width:var(--max);margin:0 auto;padding:0 26px}.nav{display:flex;align-items:center;justify-content:space-between;padding:24px 0;border-bottom:1px solid var(--line)}.brand{font-weight:750;letter-spacing:-.04em;font-size:21px;color:var(--text)}.brand span{color:var(--accent)}.navlinks{display:flex;gap:24px;align-items:center;font-size:14px;color:var(--muted)}
    .status{border:1px solid #34513f;color:var(--green);padding:4px 9px;border-radius:99px;font-size:11px;letter-spacing:.12em;text-transform:uppercase}.hero{padding:86px 0 66px;max-width:850px}.eyebrow{color:var(--accent);text-transform:uppercase;letter-spacing:.16em;font-size:12px;font-weight:700}.hero h1{font-size:clamp(42px,7vw,70px);line-height:1.04;letter-spacing:-.065em;margin:18px 0 22px;max-width:820px}.hero p{color:var(--muted);font-size:19px;max-width:720px;margin:0 0 30px}.actions{display:flex;gap:12px;flex-wrap:wrap}.btn{display:inline-block;padding:11px 17px;border:1px solid var(--line);border-radius:9px;color:var(--text);font-weight:650;font-size:14px}.btn.primary{background:var(--accent);color:#08101e;border-color:var(--accent)}
    .grid{display:grid;grid-template-columns:repeat(3,1fr);gap:14px;margin:10px 0 68px}.card{border:1px solid var(--line);background:linear-gradient(180deg,var(--panel),#0d121b);border-radius:14px;padding:22px}.card h3{font-size:16px;margin:0 0 8px}.card p{margin:0;color:var(--muted);font-size:14px}.section{padding:34px 0 60px;border-top:1px solid var(--line)}.section h2{font-size:28px;letter-spacing:-.04em;margin:0 0 8px}.intro{color:var(--muted);max-width:760px;margin:0 0 24px}.split{display:grid;grid-template-columns:1fr 1fr;gap:18px;align-items:start}.codebox{background:#06080c;border:1px solid var(--line);border-radius:12px;overflow:hidden}.codehead{padding:10px 15px;border-bottom:1px solid var(--line);font-size:12px;color:var(--muted);display:flex;justify-content:space-between}.codebox pre{margin:0;padding:18px;overflow:auto;color:#d8e5fa;font:13px/1.7 ui-monospace,SFMono-Regular,Consolas,monospace}.featurelist{padding:0;margin:0;list-style:none}.featurelist li{padding:10px 0;border-bottom:1px solid var(--line);color:var(--muted)}.featurelist strong{color:var(--text)}
    .notice{border:1px solid #64522b;background:#19170f;border-radius:12px;padding:18px 20px;color:#dfd0a4}.notice strong{color:#fff0c4}.limits{display:grid;grid-template-columns:repeat(2,1fr);gap:12px}.limit{padding:16px 18px;border:1px solid var(--line);border-radius:10px;background:var(--panel)}.limit strong{display:block;color:var(--text);font-size:15px}.limit span{font-size:13px;color:var(--muted)}.footer{padding:28px 0 42px;border-top:1px solid var(--line);display:flex;justify-content:space-between;gap:18px;color:var(--muted);font-size:13px}
    @media(max-width:760px){.grid{grid-template-columns:1fr}.split{grid-template-columns:1fr}.limits{grid-template-columns:1fr}.hero{padding:60px 0 48px}.navlinks{gap:12px}.status{display:none}.footer{display:block}}
  </style>
</head>
<body>
<div class="wrap">
  <nav class="nav"><a class="brand" href="/">Agent<span>Eye</span></a><div class="navlinks"><span class="status">Private beta</span><a href="/docs">Documentation</a><a href="/openapi.json">OpenAPI</a></div></nav>
  <header class="hero">
    <div class="eyebrow">Web extraction API · Go</div>
    <h1>Give AI agents the useful part of a webpage.</h1>
    <p>AgentEye fetches supported HTML pages, removes common page clutter, and returns structured JSON with a quality signal. When extraction fails, it returns a reason instead of pretending the result is useful.</p>
    <div class="actions"><a class="btn primary" href="/docs">Read the API docs</a><a class="btn" href="/openapi.json">View OpenAPI spec</a></div>
  </header>

  <section class="grid" aria-label="Product features">
    <article class="card"><h3>Quality-gated results</h3><p>Minimum text checks and navigation-only detection help reject pages that do not contain enough usable content.</p></article>
    <article class="card"><h3>Explicit failure reasons</h3><p>Machine-readable outcomes such as <code>timeout</code>, <code>navigation_only</code>, and <code>ssrf_blocked</code> help your application decide what to do next.</p></article>
    <article class="card"><h3>Bounded, SSRF-aware fetching</h3><p>Private and special-use destinations are blocked. Fetch time, response size, redirects, and concurrent work are bounded.</p></article>
  </section>

  <section class="section">
    <h2>One request. Structured content.</h2>
    <p class="intro">Call the API from your backend. Keep your API key on the server; never put it in a public browser bundle or mobile app.</p>
    <div class="split">
      <div class="codebox"><div class="codehead"><span>curl</span><span>POST /v1/extract</span></div><pre>curl -X POST {{.BaseURL}}/v1/extract \
  -H "X-API-Key: $AGENTEYE_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"url":"https://example.com"}'</pre></div>
      <ul class="featurelist">
        <li><strong>Input:</strong> one public HTTP or HTTPS URL.</li>
        <li><strong>Output:</strong> title, description, text, language, canonical URL, headings, links, and quality metrics.</li>
        <li><strong>Decision signal:</strong> <code>billable</code> is true only when extraction passes the current quality checks.</li>
        <li><strong>Debugging:</strong> every extraction response includes a request ID that is also written to application logs; target URLs and API keys are omitted from those logs.</li>
      </ul>
    </div>
  </section>

  <section class="section">
    <h2>Current operating limits</h2>
    <p class="intro">These are intentional V1 boundaries, not promises that every website can be extracted.</p>
    <div class="limits">
      <div class="limit"><strong>HTML and XHTML only</strong><span>PDFs, images, video, and other binary content types are not supported.</span></div>
      <div class="limit"><strong>JavaScript is not executed</strong><span>Client-rendered pages may return <code>js_required</code> or insufficient content.</span></div>
      <div class="limit"><strong>HTTP timeout: 3 seconds by default</strong><span>Configurable with <code>HTTP_TIMEOUT_SECONDS</code>, capped at 5 seconds. Total extraction deadline: 6 seconds.</span></div>
      <div class="limit"><strong>Source response: 5 MiB by default</strong><span>Configurable with <code>MAX_BODY_BYTES</code>, capped at 10 MiB.</span></div>
      <div class="limit"><strong>Bounded output</strong><span>Up to 12,000 text characters, 15 headings, and 25 links per result.</span></div>
      <div class="limit"><strong>Small-instance protection</strong><span>8 concurrent extractions by default per instance. Excess work receives <code>service_busy</code>.</span></div>
    </div>
  </section>

  <section class="section">
    <h2>Designed to be honest about failure</h2>
    <p class="intro">AgentEye does not bypass logins, paywalls, CAPTCHAs, anti-bot systems, or website access controls. It does not guarantee extraction from every domain. Pages that need browser execution, cookies, or authentication are outside the current V1 scope.</p>
    <div class="notice"><strong>Billing status: not enabled.</strong> The API does not collect payments today. <code>billable</code> means a result passed the current quality checks; <code>charged</code> remains false until a real billing provider and customer billing system are connected. No paid plan or “100 free requests” quota is active yet.</div>
  </section>

  <section class="section">
    <h2>Private beta, not a finished billing platform</h2>
    <p class="intro">Testers can receive API keys provisioned manually. There are not yet customer accounts, a self-service dashboard, per-customer monthly quotas, usage history, payment collection, or an uptime SLA. The current concurrency cap protects the instance; it is not a customer rate limit.</p>
    <div class="actions"><a class="btn primary" href="/docs">Integrate AgentEye</a><a class="btn" href="/docs#billing">Private beta details</a></div>
  </section>

  <footer class="footer"><span>AgentEye · V1 private beta</span><span><a href="/docs">Docs</a> · <a href="/openapi.json">OpenAPI</a> · <a href="/health">Health</a></span></footer>
</div>
</body>
</html>`

const docsHTML = `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <meta name="description" content="AgentEye API documentation: authentication, request format, response schema, limits, error codes, and examples.">
  <title>AgentEye API Documentation</title>
  <style>
    :root{color-scheme:dark;--bg:#090b10;--panel:#111621;--line:#273143;--text:#edf2f8;--muted:#a6b1c2;--accent:#8ab4ff;--warn:#e2c783;--max:1080px}
    *{box-sizing:border-box}body{margin:0;background:var(--bg);color:var(--text);font:15px/1.7 Inter,ui-sans-serif,system-ui,-apple-system,"Segoe UI",sans-serif}.wrap{max-width:var(--max);margin:0 auto;padding:0 24px}.nav{display:flex;justify-content:space-between;align-items:center;padding:22px 0;border-bottom:1px solid var(--line)}.brand{font-size:21px;font-weight:750;letter-spacing:-.04em;color:var(--text);text-decoration:none}.brand span{color:var(--accent)}.nav a{color:var(--accent);text-decoration:none}.navlinks{display:flex;gap:20px;font-size:14px}.hero{padding:52px 0 30px}.eyebrow{color:var(--accent);font-size:12px;letter-spacing:.15em;text-transform:uppercase}.hero h1{font-size:42px;line-height:1.1;letter-spacing:-.05em;margin:10px 0}.hero p{color:var(--muted);max-width:760px}.layout{display:grid;grid-template-columns:230px minmax(0,1fr);gap:36px;padding-bottom:60px}.side{position:sticky;top:18px;align-self:start;border:1px solid var(--line);border-radius:10px;padding:16px;background:var(--panel)}.side strong{display:block;margin-bottom:8px}.side a{display:block;color:var(--muted);font-size:13px;padding:4px 0;text-decoration:none}.side a:hover{color:var(--accent)}main section{padding:24px 0;border-bottom:1px solid var(--line);scroll-margin-top:16px}h2{font-size:23px;letter-spacing:-.03em;margin:0 0 9px}h3{font-size:16px;margin:24px 0 8px}p{color:var(--muted);margin:8px 0 14px}code{font: .91em ui-monospace,SFMono-Regular,Consolas,monospace;color:#c6d9fb;background:#151d2b;padding:2px 5px;border-radius:4px}.code{background:#06080c;border:1px solid var(--line);border-radius:10px;margin:13px 0 20px;overflow:auto}.code pre{padding:17px;margin:0;white-space:pre;overflow:auto;color:#d8e5fa;font:13px/1.7 ui-monospace,SFMono-Regular,Consolas,monospace}.endpoint{display:inline-block;border:1px solid #315c48;color:#a1e0bc;border-radius:5px;padding:2px 8px;font:12px ui-monospace,monospace}.tablewrap{overflow:auto;border:1px solid var(--line);border-radius:10px;margin:14px 0}table{border-collapse:collapse;width:100%;min-width:580px;font-size:13px}th,td{text-align:left;padding:10px 12px;border-bottom:1px solid var(--line);vertical-align:top}th{background:var(--panel);color:#dce6f5}td{color:var(--muted)}tr:last-child td{border-bottom:0}.callout{border:1px solid #66532e;background:#19170f;color:#e3d4ad;border-radius:10px;padding:15px 17px;margin:14px 0}.callout strong{color:#fff0c4}.good{color:#9de0bd}.footer{padding:24px 0 40px;color:var(--muted);font-size:13px;border-top:1px solid var(--line)}
    @media(max-width:760px){.layout{grid-template-columns:1fr}.side{position:static}.hero h1{font-size:34px}.navlinks{gap:12px}}
  </style>
</head>
<body>
<div class="wrap">
  <nav class="nav"><a class="brand" href="/">Agent<span>Eye</span></a><div class="navlinks"><a href="/">Home</a><a href="/openapi.json">OpenAPI JSON</a></div></nav>
  <header class="hero"><div class="eyebrow">AgentEye API · V1 private beta</div><h1>API documentation</h1><p>Fetch a public HTML page and receive cleaned content as JSON. AgentEye applies basic quality checks and returns explicit machine-readable reasons when it cannot produce a usable result.</p></header>
  <div class="layout">
    <aside class="side"><strong>On this page</strong><a href="#quickstart">Quick start</a><a href="#auth">Authentication</a><a href="#request">Request</a><a href="#response">Response</a><a href="#errors">Errors and HTTP status</a><a href="#limits">Limits</a><a href="#scope">Supported scope</a><a href="#billing">Billing and beta status</a><a href="#data">Data handling</a><a href="#keys">API key configuration</a></aside>
    <main>
      <section id="quickstart"><h2>Quick start</h2><p>Base URL: <code>{{.BaseURL}}</code>. The extraction endpoint is a server-to-server API. Keep your API key in an environment variable, not in source control or browser code.</p>
        <div class="code"><pre>curl -X POST {{.BaseURL}}/v1/extract \
  -H "X-API-Key: $AGENTEYE_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"url":"https://example.com"}'</pre></div>
      </section>
      <section id="auth"><h2>Authentication</h2><p>Send your key in the <code>X-API-Key</code> header. Missing or incorrect keys return HTTP <code>401</code> with reason <code>invalid_api_key</code>. Never expose this key in a browser, public repository, screenshot, or client-side mobile application.</p></section>
      <section id="request"><h2>Request format</h2><p><span class="endpoint">POST</span> <code>/v1/extract</code></p><p>Content-Type must be <code>application/json</code>. The request body is limited to 16 KiB. Unknown JSON fields and trailing JSON values are rejected.</p>
        <div class="tablewrap"><table><thead><tr><th>Field</th><th>Type</th><th>Required</th><th>Description</th></tr></thead><tbody><tr><td><code>url</code></td><td>string</td><td>Yes</td><td>Absolute public URL using <code>http</code> or <code>https</code>. Local, private, and special-use IP destinations are blocked.</td></tr></tbody></table></div>
        <h3>Python</h3><div class="code"><pre>import os
import requests

API_URL = "{{.BaseURL}}/v1/extract"
API_KEY = os.environ["AGENTEYE_API_KEY"]

response = requests.post(
    API_URL,
    headers={
        "X-API-Key": API_KEY,
        "Content-Type": "application/json",
    },
    json={"url": "https://example.com"},
    timeout=10,
)

result = response.json()
if response.ok and result.get("success"):
    content = result["data"]["text"]
    print(content)
else:
    print("AgentEye error:", response.status_code, result.get("reason"))</pre></div>
        <h3>Node.js</h3><div class="code"><pre>const response = await fetch("{{.BaseURL}}/v1/extract", {
  method: "POST",
  headers: {
    "X-API-Key": process.env.AGENTEYE_API_KEY,
    "Content-Type": "application/json",
  },
  body: JSON.stringify({ url: "https://example.com" }),
});

const result = await response.json();
if (!response.ok || !result.success) {
  throw new Error("AgentEye " + response.status + ": " + result.reason);
}
console.log(result.data.text);</pre></div>
      </section>
      <section id="response"><h2>Response fields</h2><p>A successful extraction returns HTTP <code>200</code>.</p>
        <div class="code"><pre>{
  "success": true,
  "billable": true,
  "charged": false,
  "billing_status": "not_configured",
  "reason": "",
  "url": "https://example.com",
  "data": {
    "title": "Example Domain",
    "description": "",
    "text": "This domain is for use in documentation examples...",
    "language": "en",
    "canonical_url": "",
    "headings": [],
    "links": [],
    "quality": {
      "characters": 156,
      "word_count": 25,
      "usable": true
    }
  },
  "elapsed_ms": 250,
  "request_id": "a1b2c3d4e5f607182930abcd"
}</pre></div>
        <p><code>billable</code> means the extraction passed the current quality checks. <code>charged</code> is always <code>false</code> because payment collection is not implemented. <code>billing_status</code> remains <code>not_configured</code>. Do not interpret <code>billable</code> as a payment confirmation.</p>
        <p>The <code>data</code> object contains title, optional description, cleaned text, optional language and canonical URL, up to 15 headings, up to 25 links, and quality metrics.</p>
      </section>
      <section id="errors"><h2>Errors and HTTP status</h2><p>Errors return a non-2xx HTTP status and a JSON response with <code>success:false</code>, <code>billable:false</code>, <code>charged:false</code>, a stable <code>reason</code>, and a <code>request_id</code>.</p>
        <div class="tablewrap"><table><thead><tr><th>HTTP</th><th>reason</th><th>Meaning / suggested action</th></tr></thead><tbody>
          <tr><td>400</td><td><code>invalid_json</code>, <code>url_required</code>, <code>invalid_url</code></td><td>Fix the request body or provide an absolute HTTP/HTTPS URL.</td></tr>
          <tr><td>401</td><td><code>invalid_api_key</code></td><td>Check the server-side API key.</td></tr>
          <tr><td>403</td><td><code>ssrf_blocked</code></td><td>The destination resolves to a private or special-use address. Do not retry by bypassing this control.</td></tr>
          <tr><td>504</td><td><code>timeout</code></td><td>The upstream fetch did not finish within its deadline. Retry later with backoff if appropriate.</td></tr>
          <tr><td>413</td><td><code>request_too_large</code>, <code>page_too_large</code></td><td>The JSON request or fetched page exceeded its size limit.</td></tr>
          <tr><td>415</td><td><code>unsupported_media_type</code>, <code>unsupported_content_type</code></td><td>Send JSON; target pages must return HTML or XHTML.</td></tr>
          <tr><td>422</td><td><code>navigation_only</code>, <code>insufficient_content</code>, <code>js_required</code></td><td>The page did not yield enough usable static text. Use a source with accessible HTML or a browser-rendering service.</td></tr>
          <tr><td>502</td><td><code>http_error</code>, <code>extraction_failed</code></td><td>The origin returned an unsuccessful status or extraction failed upstream.</td></tr>
          <tr><td>503</td><td><code>service_busy</code>, <code>service_unavailable</code></td><td>Retry after the <code>Retry-After</code> interval where provided.</td></tr>
        </tbody></table></div>
        <p>Every extraction response includes a <code>request_id</code>, which is also written to application logs with method, path, status, and elapsed time. The application does not log the target URL or API key. Include the request ID when reporting a problem. AgentEye does not return raw upstream HTML in error responses.</p>
      </section>
      <section id="limits"><h2>V1 limits</h2><div class="tablewrap"><table><thead><tr><th>Limit</th><th>Current behavior</th></tr></thead><tbody>
        <tr><td>Request body</td><td>16 KiB maximum.</td></tr>
        <tr><td>Accepted input</td><td>HTTP and HTTPS URLs only; private, loopback, link-local, multicast, and listed special-use IP ranges are blocked.</td></tr>
        <tr><td>Redirects</td><td>Maximum of 5 redirects; each destination is checked by the protected dialer.</td></tr>
        <tr><td>HTTP timeout</td><td>3 seconds by default; <code>HTTP_TIMEOUT_SECONDS</code> can raise it up to 5 seconds. Overall extraction context deadline is 6 seconds.</td></tr>
        <tr><td>Fetched response body</td><td>5 MiB by default; configurable with <code>MAX_BODY_BYTES</code> from 64 KiB to a maximum of 10 MiB.</td></tr>
        <tr><td>Extracted text</td><td>Up to 12,000 Unicode characters.</td></tr>
        <tr><td>Headings and links</td><td>Up to 15 headings and 25 links.</td></tr>
        <tr><td>Quality gate</td><td>At least 80 text characters and 15 words. A navigation-only heuristic is applied to shorter text pages.</td></tr>
        <tr><td>Concurrency</td><td>8 active extractions per instance by default, configurable up to 64. Saturation returns HTTP 503 <code>service_busy</code>.</td></tr>
      </tbody></table></div></section>
      <section id="scope"><h2>Supported scope and known limitations</h2><p>V1 extracts static HTML/XHTML. It does not run JavaScript, use a headless browser, authenticate to websites, manage cookies or sessions, solve CAPTCHAs, bypass paywalls, bypass anti-bot systems, or fetch PDFs and other non-HTML formats. Some public sites may still block requests or return layouts that do not pass the quality gate. Extraction is best-effort; no domain-wide success guarantee is made.</p><p>AgentEye is intended for backend-to-backend use. Browser CORS access is not enabled because API keys must remain private.</p></section>
      <section id="billing"><h2>Billing and beta status</h2><div class="callout"><strong>Payments are not enabled.</strong> No payment provider is connected, no card is charged, and no paid plan or free-request allowance is currently active. <code>billable</code> reports extraction eligibility only. <code>charged</code> is false until real billing is implemented.</div><p>The API currently has no per-customer monthly quota, requests-per-minute rate limit, self-service customer account, usage dashboard, or uptime SLA. The in-memory concurrency cap only protects one running instance and resets when the process restarts. Do not treat it as a subscription quota or durable metering system.</p></section>
      <section id="data"><h2>Data handling</h2><p>The application fetches the requested page, extracts content in memory, and returns it in the API response. It has no content database or persistent request-history store. Application logs contain the request ID, HTTP method, endpoint path, status, and elapsed time; they deliberately omit the target URL and API key. Your hosting provider may independently retain infrastructure or platform logs under its own policies. Do not send URLs containing passwords, session tokens, or other secrets.</p></section>
      <section id="keys"><h2>API key configuration</h2><p>Set one key with <code>AGENTEYE_API_KEY</code>, or provision several beta keys manually with <code>AGENTEYE_API_KEYS</code>. For multiple keys, separate values with commas, semicolons, or newlines. If <code>AGENTEYE_API_KEYS</code> is set, it takes precedence. Store keys as deployment secrets and rotate them if exposed.</p><div class="code"><pre># One key
AGENTEYE_API_KEY=replace-with-a-long-random-secret

# Or multiple manually issued beta keys
AGENTEYE_API_KEYS=beta_key_one,beta_key_two

HTTP_TIMEOUT_SECONDS=3
MAX_BODY_BYTES=5242880
MAX_CONCURRENT_EXTRACTIONS=8
PORT=8080</pre></div><p>API keys are accepted and hashed in memory at startup. There is no customer database or self-service key revocation yet; changing the environment variable and redeploying rotates the accepted keys.</p><p>OpenAPI specification: <a href="/openapi.json">{{.BaseURL}}/openapi.json</a>. Health check: <a href="/health">{{.BaseURL}}/health</a>.</p></section>
    </main>
  </div>
  <footer class="footer">AgentEye V1 private beta · <a href="/">Home</a> · <a href="/openapi.json">OpenAPI specification</a></footer>
</div>
</body>
</html>`

const openAPIDocument = `{
  "openapi": "3.1.0",
  "info": {
    "title": "AgentEye API",
    "version": "1.0.0-beta",
    "description": "Fetches supported public HTML pages and returns structured content with quality signals. Payment collection is not configured; billable indicates quality-gate eligibility only."
  },
  "servers": [{"url": "/"}],
  "paths": {
    "/health": {
      "get": {
        "summary": "Health check",
        "security": [],
        "responses": {"200": {"description": "Service is responding"}}
      }
    },
    "/v1/extract": {
      "post": {
        "summary": "Extract usable content from a public HTML page",
        "security": [{"ApiKeyAuth": []}],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "additionalProperties": false,
                "required": ["url"],
                "properties": {"url": {"type": "string", "format": "uri", "description": "Absolute HTTP or HTTPS URL"}}
              },
              "example": {"url": "https://example.com"}
            }
          }
        },
        "responses": {
          "200": {"description": "Extraction passed quality checks", "content": {"application/json": {"schema": {"$ref": "#/components/schemas/ExtractionResponse"}}}},
          "400": {"description": "Invalid JSON, missing URL, or invalid URL"},
          "401": {"description": "Invalid API key"},
          "403": {"description": "Destination blocked by SSRF protection"},
          "413": {"description": "Request body or fetched page too large"},
          "415": {"description": "Unsupported request or upstream content type"},
          "422": {"description": "Insufficient content, navigation-only page, or JavaScript required"},
          "502": {"description": "Upstream HTTP or extraction failure"},
          "503": {"description": "Instance busy or unavailable"},
          "504": {"description": "Upstream request timed out"}
        }
      }
    }
  },
  "components": {
    "securitySchemes": {
      "ApiKeyAuth": {"type": "apiKey", "in": "header", "name": "X-API-Key"}
    },
    "schemas": {
      "ExtractionResponse": {
        "type": "object",
        "required": ["success", "billable", "charged", "billing_status", "reason", "elapsed_ms", "request_id"],
        "properties": {
          "success": {"type": "boolean"},
          "billable": {"type": "boolean", "description": "True when the extraction passes the quality checks; not a payment confirmation."},
          "charged": {"type": "boolean", "const": false, "description": "Always false while payment collection is not configured."},
          "billing_status": {"type": "string", "const": "not_configured"},
          "reason": {"type": "string"},
          "url": {"type": "string"},
          "elapsed_ms": {"type": "integer"},
          "request_id": {"type": "string"},
          "data": {
            "type": "object",
            "properties": {
              "title": {"type": "string"},
              "description": {"type": "string"},
              "text": {"type": "string"},
              "language": {"type": "string"},
              "canonical_url": {"type": "string"},
              "headings": {"type": "array", "items": {"type": "object", "properties": {"level": {"type": "integer"}, "text": {"type": "string"}}}},
              "links": {"type": "array", "items": {"type": "object", "properties": {"text": {"type": "string"}, "url": {"type": "string"}}}},
              "quality": {"type": "object", "properties": {"characters": {"type": "integer"}, "word_count": {"type": "integer"}, "usable": {"type": "boolean"}}}
            }
          }
        }
      }
    }
  }
}`