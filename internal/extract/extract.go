package extract

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

var (
	ErrInvalidURL      = errors.New("invalid url")
	ErrBlockedAddress  = errors.New("destination address is not public")
	ErrTimeout         = errors.New("request timeout")
	ErrHTTPStatus      = errors.New("unexpected http status")
	ErrUnsupportedType = errors.New("unsupported content type")
	ErrTooLarge        = errors.New("response too large")
	ErrJSRequired      = errors.New("javascript rendering appears required")
	ErrLowQuality      = errors.New("not enough usable text")
	ErrNavigationOnly  = errors.New("navigation-only content")
)

type Content struct {
	Title        string    `json:"title"`
	Description  string    `json:"description,omitempty"`
	Text         string    `json:"text"`
	Language     string    `json:"language,omitempty"`
	CanonicalURL string    `json:"canonical_url,omitempty"`
	Headings     []Heading `json:"headings"`
	Links        []Link    `json:"links"`
	Quality      Quality   `json:"quality"`
}

type Heading struct {
	Level int    `json:"level"`
	Text  string `json:"text"`
}

type Link struct {
	Text string `json:"text"`
	URL  string `json:"url"`
}

type Quality struct {
	Characters int  `json:"characters"`
	WordCount  int  `json:"word_count"`
	Usable     bool `json:"usable"`
}

type Engine struct {
	timeout   time.Duration
	maxBody   int64
	transport http.RoundTripper
}

const (
	maxHTTPTimeout      = 5 * time.Second
	totalRequestTimeout = 6 * time.Second
)

func New(timeout time.Duration, maxBody int64) *Engine {
	if timeout <= 0 || timeout > maxHTTPTimeout {
		timeout = maxHTTPTimeout
	}

	return &Engine{
		timeout: timeout,
		maxBody: maxBody,
	}
}

func isTimeoutError(err error) bool {
	if err == nil {
		return false
	}

	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}

	var netErr net.Error
	return errors.As(err, &netErr) && netErr.Timeout()
}

func (e *Engine) Extract(parent context.Context, raw string) (*Content, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil {
		return nil, ErrInvalidURL
	}

	ctx, cancel := context.WithTimeout(parent, totalRequestTimeout)
	defer cancel()

	transport := e.transport
	if transport == nil {
		transport = e.safeTransport()
	}

	client := &http.Client{
		Timeout:   e.timeout,
		Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("redirect limit")
			}
			if req.URL.Scheme != "http" && req.URL.Scheme != "https" {
				return ErrInvalidURL
			}
			if req.URL.User != nil {
				return ErrInvalidURL
			}
			return nil // The dialer re-validates and pins every redirect destination.
		},
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, ErrInvalidURL
	}

	req.Header.Set("User-Agent", "AgentEye/1.0 (web content extraction)")
	req.Header.Set("Accept", "text/html,application/xhtml+xml;q=0.9")
	req.Header.Set("Accept-Encoding", "identity")

	resp, err := client.Do(req)
	if err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) ||
			errors.Is(err, ErrTimeout) || isTimeoutError(err) {
			return nil, ErrTimeout
		}

		if errors.Is(err, ErrBlockedAddress) {
			return nil, ErrBlockedAddress
		}

		return nil, fmt.Errorf("fetch: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, ErrHTTPStatus
	}

	ct := strings.ToLower(resp.Header.Get("Content-Type"))
	if !strings.Contains(ct, "text/html") && !strings.Contains(ct, "application/xhtml+xml") {
		return nil, ErrUnsupportedType
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, e.maxBody+1))
	if err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) ||
			isTimeoutError(err) {
			return nil, ErrTimeout
		}

		return nil, fmt.Errorf("read body: %w", err)
	}

	if int64(len(body)) > e.maxBody {
		return nil, ErrTooLarge
	}

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(string(body)))
	if err != nil {
		return nil, fmt.Errorf("parse html: %w", err)
	}

	// Remove page furniture and non-content elements before extracting.
	doc.Find("script,style,noscript,svg,iframe,canvas,form,button,nav,footer,header,aside,[aria-hidden=true]").Remove()
	doc.Find("[hidden], [style*='display:none'], [style*='display: none']").Remove()

	title := clean(doc.Find("title").First().Text())

	desc, _ := doc.Find(`meta[name="description"]`).First().Attr("content")
	lang, _ := doc.Find("html").First().Attr("lang")
	canonical, _ := doc.Find(`link[rel="canonical"]`).First().Attr("href")

	if canonical != "" {
		if base, er := url.Parse(resp.Request.URL.String()); er == nil {
			if ref, er := url.Parse(canonical); er == nil {
				canonical = base.ResolveReference(ref).String()
			}
		}
	}

	// Prefer semantic main content, then article, then body.
	main := doc.Find("main").First()
	if main.Length() == 0 {
		main = doc.Find("article").First()
	}
	if main.Length() == 0 {
		main = doc.Find("body").First()
	}

	text := clean(main.Text())

	if len([]rune(text)) < minTextChars {
		all := clean(doc.Find("body").Text())
		if len([]rune(all)) > len([]rune(text)) {
			text = all
		}
	}

	lower := strings.ToLower(text + " " + string(body))

	if len([]rune(text)) < minTextChars &&
		(strings.Contains(lower, "enable javascript") ||
			strings.Contains(lower, "javascript is required") ||
			strings.Contains(lower, "please turn javascript on")) {
		return nil, ErrJSRequired
	}

	runes := []rune(text)
	if len(runes) > 12000 {
		text = string(runes[:12000])
	}

	if err := evaluateQuality(text); err != nil {
		return nil, err
	}

	words := strings.Fields(text)

	headings := make([]Heading, 0, 15)

	doc.Find("h1,h2,h3").EachWithBreak(func(_ int, s *goquery.Selection) bool {
		if len(headings) >= 15 {
			return false
		}

		t := clean(s.Text())
		if t != "" {
			level := 1

			switch goquery.NodeName(s) {
			case "h2":
				level = 2
			case "h3":
				level = 3
			}

			headings = append(headings, Heading{
				Level: level,
				Text:  truncate(t, 180),
			})
		}

		return true
	})

	links := make([]Link, 0, 25)
	seen := map[string]bool{}

	base, _ := url.Parse(resp.Request.URL.String())

	doc.Find("a[href]").EachWithBreak(func(_ int, s *goquery.Selection) bool {
		if len(links) >= 25 {
			return false
		}

		href, ok := s.Attr("href")
		if !ok {
			return true
		}

		ref, er := url.Parse(strings.TrimSpace(href))
		if er != nil ||
			ref.Scheme == "mailto" ||
			ref.Scheme == "tel" ||
			ref.Scheme == "javascript" {
			return true
		}

		absolute := base.ResolveReference(ref)

		if absolute.Scheme != "http" && absolute.Scheme != "https" {
			return true
		}

		linkURL := absolute.String()

		if seen[linkURL] {
			return true
		}

		seen[linkURL] = true

		label := truncate(clean(s.Text()), 100)
		if label != "" {
			links = append(links, Link{
				Text: label,
				URL:  linkURL,
			})
		}

		return true
	})

	return &Content{
		Title:        title,
		Description:  truncate(clean(desc), 500),
		Text:         text,
		Language:     lang,
		CanonicalURL: canonical,
		Headings:     headings,
		Links:        links,
		Quality: Quality{
			Characters: len([]rune(text)),
			WordCount:  len(words),
			Usable:     true,
		},
	}, nil
}

// The custom dialer resolves DNS itself, rejects non-public answers, and connects
// to one of those exact IPs. This prevents a second DNS lookup from silently
// changing the destination between validation and connection.
func (e *Engine) safeTransport() *http.Transport {
	dialer := &net.Dialer{
		Timeout:   e.timeout,
		KeepAlive: 30 * time.Second,
	}

	return &http.Transport{
		Proxy:                 nil,
		ForceAttemptHTTP2:     true,
		TLSHandshakeTimeout:   5 * time.Second,
		ResponseHeaderTimeout: e.timeout,
		DisableCompression:    true,

		DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(address)
			if err != nil {
				return nil, ErrInvalidURL
			}

			ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
			if err != nil {
				if errors.Is(ctx.Err(), context.DeadlineExceeded) || isTimeoutError(err) {
					return nil, ErrTimeout
				}
				return nil, ErrBlockedAddress
			}

			if len(ips) == 0 {
				return nil, ErrBlockedAddress
			}

			var chosen netip.Addr

			for _, item := range ips {
				ip, ok := netip.AddrFromSlice(item.IP)
				if !ok {
					continue
				}

				ip = ip.Unmap()

				if !isPublic(ip) {
					return nil, ErrBlockedAddress
				}

				if !chosen.IsValid() {
					chosen = ip
				}
			}

			if !chosen.IsValid() {
				return nil, ErrBlockedAddress
			}

			return dialer.DialContext(
				ctx,
				network,
				net.JoinHostPort(chosen.String(), port),
			)
		},
	}
}

func isPublic(ip netip.Addr) bool {
	if !ip.IsValid() ||
		ip.IsPrivate() ||
		ip.IsLoopback() ||
		ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() ||
		ip.IsMulticast() ||
		ip.IsUnspecified() {
		return false
	}

	// Also reject special-use ranges that are not reliably classified by all Go versions.
	blocked := []string{
		"100.64.0.0/10",
		"192.0.0.0/24",
		"192.0.2.0/24",
		"198.18.0.0/15",
		"198.51.100.0/24",
		"203.0.113.0/24",
		"240.0.0.0/4",
		"2001:db8::/32",
	}

	for _, p := range blocked {
		prefix, _ := netip.ParsePrefix(p)
		if prefix.Contains(ip) {
			return false
		}
	}

	return true
}

func clean(s string) string {
	s = strings.ReplaceAll(s, "\u00a0", " ")
	fields := strings.Fields(s)
	return strings.Join(fields, " ")
}

func truncate(s string, n int) string {
	r := []rune(s)

	if len(r) > n {
		return string(r[:n])
	}

	return s
}

const (
	minTextChars            = 80
	minWordCount            = 15
	maxNavigationCheckChars = 1000
	maxNavigationRatio      = 0.15
)

var navigationKeywords = []string{
	"shop", "deals", "sign in", "sign up", "login", "register", "cart",
	"customer service", "about us", "privacy policy", "terms of use",
	"conditions of use", "contact us", "help", "faq", "shipping",
	"returns", "menu", "categories", "browse", "sell on",
}

// evaluateQuality applies the three commercial quality gates in order:
// minimum useful text, navigation-only detection, then billable success.
func evaluateQuality(text string) error {
	characters := len([]rune(text))
	words := strings.Fields(text)
	wordCount := len(words)

	if characters < minTextChars || wordCount < minWordCount {
		return ErrLowQuality
	}

	if characters < maxNavigationCheckChars {
		lower := strings.ToLower(text)
		occurrences := 0

		for _, keyword := range navigationKeywords {
			// Multi-word labels contribute their constituent navigation tokens.
			// This prevents phrases such as "customer service" and
			// "conditions of use" from being underweighted as single hits.
			occurrences += strings.Count(lower, keyword) * len(strings.Fields(keyword))
		}

		if float64(occurrences)/float64(wordCount) > maxNavigationRatio {
			return ErrNavigationOnly
		}
	}

	return nil
}