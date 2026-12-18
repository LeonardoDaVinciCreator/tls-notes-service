package markdown

import (
	"bytes"
	"fmt"
	"html"
	"regexp"
	"strings"

	"github.com/microcosm-cc/bluemonday"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"		
)

var (
	wikiLinkRegex = regexp.MustCompile(`\[\[([^\]]+)\]\]`)
	mdEngine      = goldmark.New(
		goldmark.WithExtensions(
			extension.GFM,
		),
	)
	htmlPolicy = buildPolicy()
)

func buildPolicy() *bluemonday.Policy {
	p := bluemonday.UGCPolicy()
	p.AllowURLSchemes("http", "https", "mailto", "attachment")
	p.AllowRelativeURLs(true)
	p.AllowDataURIImages()
	p.AllowAttrs("class", "data-wiki").OnElements("a")
	p.AllowAttrs("type", "checked", "disabled").OnElements("input")
	return p
}

func ExtractLinks(content string) []string {
	matches := wikiLinkRegex.FindAllStringSubmatch(content, -1)
	seen := make(map[string]bool)
	var links []string

	for _, m := range matches {
		if len(m) > 1 {
			target := strings.TrimSpace(m[1])
			key := strings.ToLower(target)
			if target != "" && !seen[key] {
				seen[key] = true
				links = append(links, target)
			}
		}
	}
	if links == nil {
		return []string{}
	}
	return links
}

func RenderHTML(content string) string {
	prepared := strings.ReplaceAll(content, `(attachment:`, `(/images/`)

	var buf bytes.Buffer
	if err := mdEngine.Convert([]byte(prepared), &buf); err != nil {
		return html.EscapeString(content)
	}

	safeHTML := htmlPolicy.Sanitize(buf.String())

	return wikiLinkRegex.ReplaceAllStringFunc(safeHTML, func(raw string) string {
		target := strings.TrimSpace(raw[2 : len(raw)-2])
		escaped := html.EscapeString(target)
		return fmt.Sprintf(`<a class="wiki-link" data-wiki="%s">[[%s]]</a>`, escaped, escaped)
	})
}