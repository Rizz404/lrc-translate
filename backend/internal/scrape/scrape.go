// Package scrape fetches a user-provided web page and extracts its readable
// text, for scraping + alignment.
//
// Design note (see docs/decisions.md, ADR-005): the original plan sketched an
// auto-discovery scraper against a fixed target like a lyrics wiki. During
// implementation, the obvious candidate databases turned out to be
// unusable: lyricstranslate.com's robots.txt explicitly disallows AI/bot
// user-agents (including Claude), and Fandom sits behind bot-blocking that
// makes even fetching robots.txt fail. Rather than working around either of
// those, this package scrapes whatever URL the *user* pastes in — content
// they already found and chose to use — and still performs its own
// robots.txt courtesy check against that URL before fetching, so it
// respects whatever policy the target site (any site) declares.
//
// utatime.com (see utatime.go) is the one exception with a site-aware
// parser and best-effort URL auto-discovery.
package scrape

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/temoto/robotstxt"
)

// userAgent identifies this tool honestly to servers it talks to, rather
// than spoofing a browser.
const userAgent = "lrc-translate-bot/0.1 (+personal lyric-translation tool; fetches only URLs a user explicitly supplies)"

// ErrDisallowedByRobots is returned when the target site's robots.txt
// disallows this bot from fetching the requested path.
var ErrDisallowedByRobots = fmt.Errorf("scraping disallowed by the site's robots.txt")

// Scrape fetches rawURL (after checking robots.txt) and returns its
// extracted translation text (suitable as input to align.Align) plus a
// romanization when the source provides one (currently only utatime.com —
// see utatime.go; every other site returns romanized == "") and a language
// code for that translation text (currently only utatime.com, from its
// picked subtab — see utatimeLangCode; every other site returns language ==
// "" since generic HTML carries no reliable language signal, and the caller
// is expected to ask the user instead — see db.ScrapeSource.Language).
func Scrape(ctx context.Context, rawURL string) (translation, romanized, language string, err error) {
	target, err := url.Parse(rawURL)
	if err != nil {
		return "", "", "", ErrInvalidURL
	}
	ctx, cancel := context.WithTimeout(ctx, fetchTimeout)
	defer cancel()

	html, final, err := fetch(ctx, target)
	if err != nil {
		return "", "", "", err
	}

	if isUtatimeHost(final.Hostname()) {
		return parseUtatimeHTML(html)
	}

	text, err := extractText(html)
	if err != nil {
		return "", "", "", err
	}
	return text, "", "", nil
}

func checkRobots(ctx context.Context, target *url.URL) (bool, error) {
	robotsURL := &url.URL{Scheme: target.Scheme, Host: target.Host, Path: "/robots.txt"}
	body, _, status, err := get(ctx, robotsURL, maxRobotsBytes, nil)
	if err != nil {
		return false, err
	}

	if status != http.StatusOK {
		// No robots.txt (404) or inaccessible -> treat as "no restrictions
		// declared" rather than blocking the user's request.
		return true, nil
	}

	// What lies beyond the limit is ignored.
	robots, err := robotstxt.FromBytes(body[:min(len(body), maxRobotsBytes)])
	if err != nil {
		return false, err
	}

	return robots.TestAgent(target.RequestURI(), userAgent), nil
}

// noiseTagsSelector removes elements that are never lyric/translation
// content: scripts, styles, navigation chrome, and common ad/comment
// containers.
const noiseTagsSelector = "script, style, nav, header, footer, aside, form, noscript, iframe, svg"

var whitespaceRe = regexp.MustCompile(`[ \t]+`)

// maxTextBytes is far more than the words of a song need.
const maxTextBytes = 256 << 10

// extractText pulls readable text out of raw HTML using a generic
// readability-style heuristic: strip non-content chrome, then read text
// from block-level elements (p, li, br-separated div/td content), one
// output line per element, deduplicating immediate repeats and dropping
// very short boilerplate fragments.
func extractText(html string) (string, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return "", fmt.Errorf("parse HTML: %w", err)
	}

	doc.Find(noiseTagsSelector).Remove()

	var lines []string
	seenLast := ""
	size := 0

	doc.Find("p, li, td, div, span").EachWithBreak(func(_ int, sel *goquery.Selection) bool {
		// Only take elements whose direct text (not just descendant text)
		// is non-trivial, to avoid emitting the same paragraph once per
		// wrapping container.
		if sel.Children().Length() > 0 && !hasDirectText(sel) {
			return true
		}

		text := strings.TrimSpace(whitespaceRe.ReplaceAllString(sel.Text(), " "))
		if text == "" || len([]rune(text)) < 2 {
			return true
		}
		if text == seenLast {
			return true // collapse immediate duplicates (nested containers, etc.)
		}

		// Nested elements repeat their text, so the result can outgrow the page.
		if size += len(text); size > maxTextBytes {
			return false
		}
		lines = append(lines, text)
		seenLast = text
		return true
	})

	if len(lines) == 0 {
		return "", fmt.Errorf("no readable text found on page")
	}

	return strings.Join(lines, "\n"), nil
}

// hasDirectText reports whether sel has non-whitespace text as a direct
// child text node (not just nested inside child elements).
func hasDirectText(sel *goquery.Selection) bool {
	direct := false
	sel.Contents().Each(func(_ int, c *goquery.Selection) {
		if goquery.NodeName(c) == "#text" && strings.TrimSpace(c.Text()) != "" {
			direct = true
		}
	})
	return direct
}
