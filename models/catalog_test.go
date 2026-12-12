package models

import "testing"

func TestBookAndPaperCards(t *testing.T) {
	db := SetupTestDB(t)
	uid := SeedUser(t, db, "catalog@example.org", "catalog", "test", RoleEditor)
	t.Cleanup(func() { CleanupUser(t, db, uid) })
	var book, genre int
	if err := db.QueryRow("INSERT INTO books (title,slug,user_id,publication_date,last_edit_date) VALUES ('Catalog','catalog-test',$1,now(),now()) RETURNING book_id", uid).Scan(&book); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = db.Exec("DELETE FROM books WHERE book_id=$1", book) })
	books := BookService{DB: db}
	plain, err := books.GetByID(book)
	if err != nil || len(plain.Genres) != 0 {
		t.Fatalf("book without genres: %v", err)
	}
	if err := db.QueryRow("INSERT INTO book_genres (genre_name) VALUES ('Catalog test') RETURNING genre_id").Scan(&genre); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = db.Exec("DELETE FROM book_genres WHERE genre_id=$1", genre) })
	if err := books.AddGenres(book, []int{genre}); err != nil {
		t.Fatal(err)
	}
	full, err := books.GetBySlug("catalog-test")
	if err != nil || len(full.Genres) != 1 || full.Genres[0].ID != genre || full.Genres[0].CreatedAt.IsZero() {
		t.Fatalf("book with genre: %v", err)
	}
	papers := PaperService{DB: db}
	var paper int
	if err := db.QueryRow("INSERT INTO papers (title,slug,user_id,is_published) VALUES ('Catalog','catalog-test',$1,true) RETURNING paper_id", uid).Scan(&paper); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = db.Exec("DELETE FROM papers WHERE paper_id=$1", paper) })
	all, err := papers.GetPublishedPapers()
	if err != nil || len(all.Papers) == 0 {
		t.Fatalf("paper list: %v", err)
	}
	filtered, err := papers.GetPublishedPapersByArea(-1)
	if err != nil || len(filtered) != 0 {
		t.Fatalf("unrelated area: %v", err)
	}
}
