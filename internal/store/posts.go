package store

import (
	"context"
	"database/sql"
	
	"encoding/json"
)

type PostStore struct {
	db *sql.DB
}
type Post struct {
	ID        int64    `json:"id"`
	Content   string   `json:"content"`
	Title     string   `json:"title"`
	UserId    int64    `json:"user_id"`
	Tags      []string `json:"tags"`
	CreatedAt string   `json:"created_at"`
	UpdatedAt string   `json:"updated_at"`
}

func (p *PostStore) CreatePost(ctx context.Context, post *Post) error {
	// Convert tags → JSON
	tagsJSON, err := json.Marshal(post.Tags)
	if err != nil {
		return err
	}

	query := `
	INSERT INTO posts (content, title, user_id, tags, created_at, updated_at)
	VALUES ($1, $2, $3, $4, NOW(), NOW())
	RETURNING id, created_at, updated_at
	`

	return p.db.QueryRowContext(
		ctx,
		query,
		post.Content,
		post.Title,
		post.UserId,
		tagsJSON,
	).Scan(
		&post.ID,
		&post.CreatedAt,
		&post.UpdatedAt,
	)
}
func (p *PostStore) GetPosts() {
	// Implement the logic to retrieve posts from the database
}
