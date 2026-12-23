package main

import (
	"database/sql"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"anshumanbiswas.com/blog/models"
	"anshumanbiswas.com/blog/utils"
)

// rssHandler returns an RSS 2.0 feed of published posts.
func rssHandler(ps *models.PostService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		posts, err := ps.FeedPosts(r.Context())
		if err != nil {
			http.Error(w, "Failed to generate feed", http.StatusInternalServerError)
			return
		}

		baseURL := xmlEscape(strings.TrimRight(getenvDefault("APP_BASE_URL", utils.PublicOrigin), "/"))

		w.Header().Set(headerContentType, "application/rss+xml; charset=utf-8")
		w.Header().Set(headerCacheCtrl, "public, max-age=300")

		if _, err := fmt.Fprintf(w, `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0" xmlns:atom="http://www.w3.org/2005/Atom">
<channel>
  <title>Anshuman Biswas - Engineering Insights</title>
  <link>%s</link>
  <description>Deep dives into software architecture, cloud infrastructure, and scalable system design.</description>
  <language>en-us</language>
  <atom:link href="%s/rss" rel="self" type="application/rss+xml"/>
`, baseURL, baseURL); err != nil {
			return
		}

		for _, post := range posts {
			title := xmlEscape(post.Title)
			link := baseURL + "/blog/" + xmlEscape(url.PathEscape(post.Slug))
			desc := []rune(utils.StripHTML(string(post.ContentHTML)))
			if len(desc) > 500 {
				desc = append(desc[:500], '.', '.', '.')
			}
			if _, err := fmt.Fprintf(w, `  <item>
    <title>%s</title>
    <link>%s</link>
    <guid>%s</guid>
    <description>%s</description>
    <pubDate>%s</pubDate>
  </item>
`, title, link, link, xmlEscape(string(desc)), post.Date.UTC().Format(time.RFC1123Z)); err != nil {
				return
			}
		}

		_, _ = fmt.Fprint(w, "</channel>\n</rss>")
	}
}

func xmlEscape(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	s = strings.ReplaceAll(s, "\"", "&quot;")
	s = strings.ReplaceAll(s, "'", "&apos;")
	return s
}

const llmsTxt = `# Engineering Insights

> Field notes on cybersecurity, AI agents, and cloud infrastructure from a group of engineers. The site was created by Anshuman Biswas.

## Sections

- [Articles](https://anshumanbiswas.com/): Technical articles
- [Guides](https://anshumanbiswas.com/guides): Long-form tutorials
- [Slides](https://anshumanbiswas.com/slides): Presentations
- [Books](https://anshumanbiswas.com/books): Book notes and reviews
- [Papers](https://anshumanbiswas.com/papers): Research paper reviews
- [About](https://anshumanbiswas.com/about): About the blog

## Full index

- [Sitemap](https://anshumanbiswas.com/sitemap.xml): Published articles, guides, slides, books and papers
- [RSS](https://anshumanbiswas.com/rss): Latest articles

## Usage

- Cite the article URL and credit the author named on that article.
`

// llmsTxtHandler describes the site for AI assistants.
func llmsTxtHandler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set(headerContentType, "text/plain; charset=utf-8")
	w.Header().Set(headerCacheCtrl, "public, max-age=86400")
	_, _ = w.Write([]byte(llmsTxt))
}

// robotsTxtHandler returns the robots.txt content for crawlers.
func robotsTxtHandler() http.HandlerFunc {
	body := `User-agent: *
Allow: /
Disallow: /admin/
Disallow: /api/
Disallow: /users/me
Disallow: /my-posts
Disallow: /api-access
Disallow: /signin
Disallow: /signup
Disallow: /draw/*/edit

Sitemap: https://anshumanbiswas.com/sitemap.xml

`
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(headerContentType, "text/plain; charset=utf-8")
		w.Header().Set(headerCacheCtrl, "public, max-age=86400")
		_, _ = w.Write([]byte(body))
	}
}

func sitemapHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		items, err := models.Sitemap(r.Context(), db)
		if err != nil {
			http.Error(w, "Failed to generate sitemap", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set(headerContentType, "application/xml; charset=utf-8")
		w.Header().Set(headerCacheCtrl, "public, max-age=3600")
		var b strings.Builder
		b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:image="http://www.google.com/schemas/sitemap-image/1.1">
`)
		for _, path := range []string{"/", "/about", "/guides", "/slides", "/books", "/papers", "/docs/complete-formatting-guide"} {
			fmt.Fprintf(&b, "<url><loc>%s%s</loc>", utils.PublicOrigin, path)
			if path == "/about" {
				sitemapImage(&b, "/static/images/anshuman-biswas-autumn-portrait.jpg")
				sitemapImage(&b, "/static/uploads/avatars/c25316b4c6d7b680eb5b0c0e83f0647d.jpg")
			}
			b.WriteString("</url>\n")
		}
		for _, item := range items {
			fmt.Fprintf(&b, "<url><loc>%s/%s/%s</loc>", utils.PublicOrigin, item.Section, xmlEscape(url.PathEscape(item.Slug)))
			if item.Modified.Valid {
				fmt.Fprintf(&b, "<lastmod>%s</lastmod>", item.Modified.Time.Format(time.DateOnly))
			}
			sitemapImage(&b, item.Image.String)
			b.WriteString("</url>\n")
		}
		b.WriteString("</urlset>\n")
		_, _ = fmt.Fprint(w, b.String())
	}
}

func sitemapImage(b *strings.Builder, src string) {
	if image := utils.PublicImage(src); image != "" {
		fmt.Fprintf(b, "<image:image><image:loc>%s</image:loc></image:image>", xmlEscape(image))
	}
}
