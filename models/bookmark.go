package models

import (
	"database/sql"
	"time"
)

type Bookmark struct {
	ID        int       `json:"id"`
	Text      string    `json:"text"`
	URL       string    `json:"url"`
	Category  string    `json:"category"`
	OwnerID   int       `json:"owner_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func CreateBookmark(db *sql.DB, text, url, category string, ownerID int) (*Bookmark, error) {
	result, err := db.Exec(
		"INSERT INTO bookmarks (text, url, category, owner_id) VALUES (?, ?, ?, ?)",
		text, url, category, ownerID,
	)
	if err != nil {
		return nil, err
	}
	id, _ := result.LastInsertId()
	return GetBookmarkByID(db, int(id))
}

func GetBookmarksByUser(db *sql.DB, userID int) ([]Bookmark, error) {
	rows, err := db.Query(
		"SELECT id, text, url, category, owner_id, created_at, updated_at FROM bookmarks WHERE owner_id = ? ORDER BY created_at DESC",
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bookmarks []Bookmark
	for rows.Next() {
		var b Bookmark
		if err := rows.Scan(&b.ID, &b.Text, &b.URL, &b.Category, &b.OwnerID, &b.CreatedAt, &b.UpdatedAt); err != nil {
			return nil, err
		}
		bookmarks = append(bookmarks, b)
	}
	if bookmarks == nil {
		bookmarks = []Bookmark{}
	}
	return bookmarks, rows.Err()
}

func GetBookmarkByID(db *sql.DB, id int) (*Bookmark, error) {
	b := &Bookmark{}
	err := db.QueryRow(
		"SELECT id, text, url, category, owner_id, created_at, updated_at FROM bookmarks WHERE id = ?", id,
	).Scan(&b.ID, &b.Text, &b.URL, &b.Category, &b.OwnerID, &b.CreatedAt, &b.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return b, nil
}

func UpdateBookmark(db *sql.DB, id int, text, url, category string) error {
	_, err := db.Exec(
		"UPDATE bookmarks SET text = ?, url = ?, category = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?",
		text, url, category, id,
	)
	return err
}

func DeleteBookmark(db *sql.DB, id int) error {
	_, err := db.Exec("DELETE FROM bookmarks WHERE id = ?", id)
	return err
}