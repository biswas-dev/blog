package controllers

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"anshumanbiswas.com/blog/models"
	"anshumanbiswas.com/blog/templates"
	"anshumanbiswas.com/blog/utils"
	"anshumanbiswas.com/blog/views"
)

func TestPageSessionScope(t *testing.T) {
	db := setupTestDB(t)
	const email = "page-session@example.org"
	uid := seedUser(t, db, email, "page-session", "example", 1)
	defer cleanupUser(t, db, uid)
	ss := &models.SessionService{DB: db}
	session, err := ss.Create(uid)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("GET", "/", nil)
	req.AddCookie(&http.Cookie{Name: utils.CookieUserEmail, Value: email})
	req.AddCookie(&http.Cookie{Name: utils.CookieSession, Value: session.Token})
	page := utils.WithSessionLookup(req, ss)
	u, err := utils.IsUserLoggedIn(page, ss)
	if err != nil || u.UserID != uid {
		t.Fatalf("session: %v", err)
	}
	u.UserID = 0
	if _, err := db.Exec("DELETE FROM sessions WHERE user_id=$1", uid); err != nil {
		t.Fatal(err)
	}
	if u, err := utils.IsUserLoggedIn(page, ss); err != nil || u.UserID != uid {
		t.Error("analytics lost the verified identity")
	}
	if _, err := utils.IsUserLoggedIn(utils.WithSessionLookup(req, ss), ss); err == nil {
		t.Error("session leaked across requests")
	}
}

func TestArchiveAndFeed(t *testing.T) {
	db := setupTestDB(t)
	uid := seedUser(t, db, "archive@example.org", "archive-test", "example", 1)
	defer cleanupUser(t, db, uid)
	cid := seedCategory(t, db, "Archive Test")
	defer cleanupCategory(t, db, cid)
	for i := 0; i < 7; i++ {
		slug := fmt.Sprintf("archive-sample-%d", i)
		id := seedPost(t, db, uid, cid, slug, "Sample body", slug, i != 0)
		defer cleanupPost(t, db, id)
	}
	ps := &models.PostService{DB: db}
	u := Users{PostService: ps}
	u.Templates.Home = views.Must(views.ParseFS(templates.FS, "home.gohtml", "tailwind.gohtml"))
	for path, expected := range map[string]string{"/": `rel="next" href="/?page=2"`, "/?page=2": `href="https://anshumanbiswas.com/?page=2"`, "/?page=0": "", "/?page=4294967296": "", "/?page=999999": ""} {
		w := httptest.NewRecorder()
		u.Home(w, httptest.NewRequest("GET", path, nil))
		if expected == "" {
			if w.Code != 404 {
				t.Errorf("%s: %d", path, w.Code)
			}
			continue
		}
		if w.Code != 200 || !strings.Contains(w.Body.String(), expected) {
			t.Errorf("%s missing %q", path, expected)
		}
	}
	items, err := models.Sitemap(t.Context(), db)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, i := range items {
		if i.Slug == "archive-sample-0" {
			t.Fatal("draft in sitemap")
		}
		if i.Slug == "archive-sample-1" {
			found = true
		}
	}
	if !found {
		t.Fatal("missing published article")
	}
	posts, err := ps.FeedPosts(t.Context())
	if err != nil || len(posts) == 0 {
		t.Fatalf("feed: %v", err)
	}
	for _, post := range posts {
		if post.Slug == "archive-sample-0" {
			t.Fatal("draft in feed")
		}
	}
}
