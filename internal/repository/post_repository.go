package repository

import (
	"database/sql"
	"github.com/Zaid737/Blogify-API/internal/models"
)

type PostRepository struct {
	db *sql.DB
}

func NewPostRepository(db *sql.DB) *PostRepository {
	return &PostRepository{db : db}
}


func (r *PostRepository) Create(post models.Post) (models.Post, error) {
	query := `
	INSERT INTO posts (title, content, author_id)
	VALUES($1, $2, $3)
	RETURNING id, created_at
	`

	err := r.db.QueryRow(
		query,
		post.Title,
		post.Content,
		post.AuthorID,
	).Scan(&post.ID, &post.CreatedAt)

	if err != nil {
		return post, err
	}

	return post, nil
}


func (r *PostRepository) FindAll() ([]models.Post, error) {
	rows, err := r.db.Query(`
		SELECT id, title, content, author_id, created_at
		FROM posts
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []models.Post

	for rows.Next() {
		var post models.Post
		rows.Scan(
			&post.ID,
			&post.Title,
			&post.Content,
			&post.AuthorID,
			&post.CreatedAt,
		)
		posts = append(posts, post)
	}
	return posts, nil
}


func (r *PostRepository) FindByID(id int) (models.Post, error) {
	var post models.Post

	err := r.db.QueryRow(`
	SELECT id, title, content, author_id, created_at
	FROM posts WHERE id = $1
	`, id).Scan(
		&post.ID,
		&post.Title,
		&post.Content,
		&post.AuthorID,
		&post.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return post, models.ErrNotFound
	}
	if err != nil {
		return post, err
	}

	return post, nil
}