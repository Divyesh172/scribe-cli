package scraper

import (
	"regexp"
	"strings"
	"time"

	"github.com/gocolly/colly/v2"
	"golang.org/x/net/html/charset" // go get golang.org/x/net
)

// PlatformConfig holds the CSS selectors for a specific site.
// This allows you to support new sites by just adding a new config.
type PlatformConfig struct {
	ContentSelector  string
	TitleSelector    string
	NextPageSelector string
}

// ScrapedChapter is the transient data before it hits your DB.
type ScrapedChapter struct {
	Title      string
	RawContent string
	NextURL    string
}

// FetchChapter pulls the raw Chinese text from a given URL.
func FetchChapter(url string, cfg PlatformConfig) (*ScrapedChapter, error) {
	c := colly.NewCollector(
		colly.UserAgent("Mozilla/5.0 (X11; Ubuntu; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"),
	)

	c.OnRequest(func(r *colly.Request) {
			r.Headers.Set("User-Agent", "Mozilla/5.0 (X11; Ubuntu; Linux x86_64; rv:120.0) Gecko/20100101 Firefox/120.0")
			r.Headers.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,*/*;q=0.8")
			r.Headers.Set("Accept-Language", "en-US,en;q=0.5")
			r.Headers.Set("Referer", "https://www.69shuba.com/") // Very important: websites check where you came from
			r.Headers.Set("Connection", "keep-alive")
			r.Headers.Set("Upgrade-Insecure-Requests", "1")
	})

	// Set a 2-second random delay so you don't hammer the server
	c.Limit(&colly.LimitRule{
		DomainGlob:  "*",
		RandomDelay: 2 * time.Second,
	})

	result := &ScrapedChapter{}

	// Extract Title
	c.OnHTML(cfg.TitleSelector, func(e *colly.HTMLElement) {
		result.Title = strings.TrimSpace(e.Text)
	})

	// Extract Content
	c.OnHTML(cfg.ContentSelector, func(e *colly.HTMLElement) {
		result.RawContent = CleanText(e.Text)
	})

	// Extract Next Chapter Link (for automation)
	c.OnHTML(cfg.NextPageSelector, func(e *colly.HTMLElement) {
		result.NextURL = e.Request.AbsoluteURL(e.Attr("href"))
	})

	c.OnResponse(func(r *colly.Response) {
		utf8Body, err := decodeRTBody(r.Body, r.Headers.Get("Content-Type"))
		if err == nil {
			r.Body = utf8Body
		}
	})

	err := c.Visit(url)
	if err != nil {
		return nil, err
	}

	return result, nil
}

func decodeRTBody(body []byte, contentType string) ([]byte, error) {
	// DetermineEncoding looks at the HTML meta tags and headers to see if it's GBK
	e, _, _ := charset.DetermineEncoding(body, contentType)

	// Convert the raw bytes (GBK) into UTF-8 bytes
	return e.NewDecoder().Bytes(body)
}

// CleanText is your "Digital Janitor."
// It removes ads, site watermarks, and excessive whitespace using Regex.
func CleanText(input string) string {
	// 1. Remove common site watermarks (Add your own as you find them)
	watermarks := []string{
		`請記住.*`,                  // "Please remember..."
		`\(本章完\)`,                // "(End of chapter)"
		`www\.[a-z0-9]+\.[a-z]+`, // Domain names
	}

	output := input
	for _, wm := range watermarks {
		re := regexp.MustCompile(wm)
		output = re.ReplaceAllString(output, "")
	}

	// 2. Normalize whitespace and newlines
	output = strings.ReplaceAll(output, "\t", "")
	output = regexp.MustCompile(`\n{3,}`).ReplaceAllString(output, "\n\n")

	return strings.TrimSpace(output)
}
