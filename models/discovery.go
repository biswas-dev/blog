package models

import (
	"context"
	"database/sql"
	"html/template"
	"time"
)

type FeedPost struct {
	Title, Slug string
	Date        time.Time
	ContentHTML template.HTML
}

// FeedPosts skips categories, author profiles and reading times that RSS does not use.
func (ps *PostService) FeedPosts(ctx context.Context) ([]FeedPost, error) {
	rows, err := ps.DB.QueryContext(ctx, `SELECT title,slug,COALESCE(publication_date,created_at),content
 FROM posts WHERE is_published ORDER BY created_at DESC, post_id DESC LIMIT 20`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	posts := make([]FeedPost, 0, 20)
	for rows.Next() {
		var p FeedPost
		var body string
		if err := rows.Scan(&p.Title, &p.Slug, &p.Date, &body); err != nil {
			return nil, err
		}
		p.ContentHTML = template.HTML(RenderContent(previewContentRaw(body)))
		posts = append(posts, p)
	}
	return posts, rows.Err()
}

type SitemapItem struct {
	Section, Slug string
	Modified      sql.NullTime
	Image         sql.NullString
}

// Sitemap reads public metadata in one snapshot without fetching or rendering article bodies.
func Sitemap(ctx context.Context, db *sql.DB) ([]SitemapItem, error) {
	rows, err := db.QueryContext(ctx, `
 SELECT 'blog',slug,COALESCE(last_edit_date,created_at),featured_image_url FROM posts WHERE is_published
 UNION ALL SELECT 'slides',slug,updated_at,featured_image_url FROM slides WHERE is_published AND COALESCE(password_hash,'')=''
 UNION ALL SELECT 'guides',slug,updated_at,featured_image_url FROM guides WHERE is_published
 UNION ALL SELECT 'books',slug,updated_at,cover_image_url FROM books WHERE is_published
 UNION ALL SELECT 'papers',slug,updated_at,cover_image_url FROM papers WHERE is_published
 UNION ALL SELECT 'tags',category_name,NULL,NULL FROM categories
 UNION ALL SELECT 'books/genre',genre_name,NULL,NULL FROM book_genres
 UNION ALL SELECT 'papers/area',area_name,NULL,NULL FROM paper_research_areas a
 WHERE EXISTS (SELECT 1 FROM paper_research_area_map m JOIN papers p USING(paper_id) WHERE m.area_id=a.area_id AND p.is_published)`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var items []SitemapItem
	for rows.Next() {
		var item SitemapItem
		if err := rows.Scan(&item.Section, &item.Slug, &item.Modified, &item.Image); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
