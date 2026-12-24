package og

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"html"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const (
	maxHTMLBytes   = 1 << 20
	maxImageBytes  = 8 << 20
	defaultTimeout = 10 * time.Second
	userAgent      = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0 Safari/537.36"
)

var (
	urlPattern = regexp.MustCompile(`https?://[^\s<>"']+`)
	metaTag    = regexp.MustCompile(`(?is)<meta\b[^>]*>`)
	metaAttr   = regexp.MustCompile("(?is)([a-zA-Z_:][-a-zA-Z0-9_:.]*)\\s*=\\s*(?:\"([^\"]*)\"|'([^']*)'|([^\\s\"'=<>`]+))")
)

// ExtractURL returns the first HTTP or HTTPS URL found in text.
func ExtractURL(text string) (string, bool) {
	match := urlPattern.FindString(text)
	if match == "" {
		return "", false
	}
	match = strings.TrimRight(match, ".,;:!?)]}>")
	u, err := url.Parse(match)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return "", false
	}
	return match, true
}

// Fetch downloads the page at pageURL, finds its Open Graph image URL, and
// returns the image bytes.
func Fetch(ctx context.Context, pageURL string, client *http.Client) ([]byte, error) {
	if client == nil {
		client = &http.Client{Timeout: defaultTimeout}
	}
	pageBody, finalURL, err := fetchPage(ctx, client, pageURL)
	if err != nil {
		return nil, err
	}
	imageURL, ok := parseImageURL(pageBody, finalURL)
	if !ok {
		return nil, errors.New("og: no image metadata")
	}
	return fetchImage(ctx, client, imageURL)
}

func fetchPage(ctx context.Context, client *http.Client, pageURL string) ([]byte, *url.URL, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, pageURL, nil)
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml")
	resp, err := client.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, nil, fmt.Errorf("og: page status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxHTMLBytes))
	if err != nil {
		return nil, nil, err
	}
	finalURL := resp.Request.URL
	if finalURL == nil {
		finalURL, _ = url.Parse(pageURL)
	}
	return body, finalURL, nil
}

func parseImageURL(pageBody []byte, base *url.URL) (string, bool) {
	var ogImage, twitterImage string
	for _, tag := range metaTag.FindAll(pageBody, -1) {
		attrs := metaAttributes(tag)
		key := strings.ToLower(attrs["property"])
		if key == "" {
			key = strings.ToLower(attrs["name"])
		}
		content := attrs["content"]
		if content == "" {
			continue
		}
		switch key {
		case "og:image", "og:image:url", "og:image:secure_url":
			if ogImage == "" {
				ogImage = content
			}
		case "twitter:image", "twitter:image:src":
			if twitterImage == "" {
				twitterImage = content
			}
		}
	}
	chosen := ogImage
	if chosen == "" {
		chosen = twitterImage
	}
	if chosen == "" {
		return "", false
	}
	u, err := url.Parse(chosen)
	if err != nil {
		return "", false
	}
	if base != nil {
		u = base.ResolveReference(u)
	}
	if u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return "", false
	}
	return u.String(), true
}

func metaAttributes(tag []byte) map[string]string {
	attrs := map[string]string{}
	for _, match := range metaAttr.FindAllSubmatch(tag, -1) {
		name := strings.ToLower(string(match[1]))
		value := ""
		for i := 2; i <= 4; i++ {
			if len(match[i]) > 0 {
				value = string(match[i])
				break
			}
		}
		attrs[name] = html.UnescapeString(strings.TrimSpace(value))
	}
	return attrs
}

func fetchImage(ctx context.Context, client *http.Client, imageURL string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, imageURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "image/avif,image/webp,image/apng,image/*,*/*;q=0.8")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("og: image status %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxImageBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxImageBytes {
		return nil, errors.New("og: image too large")
	}
	if _, _, err := image.DecodeConfig(bytes.NewReader(data)); err != nil {
		return nil, fmt.Errorf("og: invalid image: %w", err)
	}
	return data, nil
}
