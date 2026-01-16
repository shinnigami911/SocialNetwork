package store

import (
	"SOCIAL/internal/pagination"
	"context"
	"database/sql"
	"errors"
	"github.com/lib/pq"
	"log"
)

type Post struct {
	ID        int64     `json:"id"`
	Content   string    `json:"content"`
	Title     string    `json:"title"`
	UserID    int64     `json:"userID"`
	Tags      []string  `json:"tags"`
	CreatedAt string    `json:"createdAt"`
	UpdatedAt string    `json:"updatedAt"`
	Version   int       `json:"version"`
	Comments  []Comment `json:"comments"`
	User      User      `json:"user"`
}

type PostWithMetadata struct {
	Post
	CommentsCount int `json:"comments_count"`
}
type PostStore struct {
	db *sql.DB
}

func (s *PostStore) Create(ctx context.Context, post *Post) error {
	query := `
		INSERT INTO posts (content,title,user_id,tags)
		VALUES ($1, $2, $3, $4) RETURNING id, created_at, updated_at
		`

	ctx, cancel := context.WithTimeout(ctx, QueryTimeoutDuration)
	defer cancel()

	err := s.db.QueryRowContext(
		ctx,
		query,
		post.Content,
		post.Title,
		post.UserID,
		pq.Array(post.Tags),
	).Scan(
		&post.ID,
		&post.CreatedAt,
		&post.UpdatedAt,
	)

	if err != nil {
		return err
	}

	return nil

}

func (s *PostStore) GetByID(ctx context.Context, postId int64) (*Post, error) {
	query := `SELECT id,user_id,content,title,tags,created_at,updated_at ,version FROM posts WHERE id = $1`
	ctx, cancel := context.WithTimeout(ctx, QueryTimeoutDuration)
	defer cancel()
	var post = &Post{}
	err := s.db.QueryRowContext(ctx, query, postId).Scan(
		&post.ID,
		&post.UserID,
		&post.Content,
		&post.Title,
		pq.Array(&post.Tags),
		&post.CreatedAt,
		&post.UpdatedAt,
		&post.Version,
	)

	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return nil, ErrNotFound
		default:
			return nil, err
		}
	}
	return post, nil
}

func (s *PostStore) Delete(ctx context.Context, postID int64) error {
	query := `DELETE FROM posts where id = $1`

	ctx, cancel := context.WithTimeout(ctx, QueryTimeoutDuration)
	defer cancel()
	result, err := s.db.ExecContext(ctx, query, postID)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *PostStore) Update(ctx context.Context, post *Post) error {
	query := `UPDATE posts 
			  SET title = $1, content = $2, version = version + 1 
			  WHERE id = $3 AND version = $4 RETURNING version`

	ctx, cancel := context.WithTimeout(ctx, QueryTimeoutDuration)
	defer cancel()

	err := s.db.QueryRowContext(ctx, query, post.Title, post.Content, post.ID, post.Version).Scan(&post.Version)
	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return ErrNotFound
		default:
			return err
		}
	}
	return nil
}

func (s *PostStore) GetUserFeed(ctx context.Context, userID int64, fq pagination.PaginatedFeedQuery) ([]PostWithMetadata, error) {
	query := `SELECT p.id,p.user_id,p.content,p.title,p.tags,p.created_at,p.updated_at,p.version,
	  			u.username,
				COUNT(c.id) AS comments_count
			  FROM posts p
			  LEFT JOIN comments c ON c.post_id = p.id
			  LEFT JOIN users u ON u.id = p.user_id
			  LEFT JOIN followers f ON f.follower_id = p.user_id OR p.user_id = $1
			  WHERE
			      (f.user_id = $1 OR p.user_id = $1 ) AND
			      (p.title ILIKE '%' || $4 || '%' OR p.content ILIKE '%' || $4 || '%') AND
			      (p.tags @> $5 OR $5 = '{}')
			  GROUP BY p.id, u.username
			  ORDER BY p.created_at ` + fq.Sort + `
	         LIMIT $2 OFFSET $3`

	if pq.Array(fq.Tags) != nil {
		log.Printf("balwant %v", fq.Tags)
	}
	ctx, cancel := context.WithTimeout(ctx, QueryTimeoutDuration)
	defer cancel()
	rows, err := s.db.QueryContext(ctx, query, userID, fq.Limit, fq.Offset, fq.Search, pq.Array(fq.Tags))

	defer rows.Close()
	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return nil, ErrNotFound
		default:
			return nil, err

		}
	}

	var feed []PostWithMetadata
	for rows.Next() {
		var post PostWithMetadata
		err := rows.Scan(
			&post.ID,
			&post.UserID,
			&post.Content,
			&post.Title,
			pq.Array(&post.Tags),
			&post.CreatedAt,
			&post.UpdatedAt,
			&post.Version,
			&post.User.Username,
			&post.CommentsCount,
		)
		if err != nil {
			return nil, err
		}
		log.Printf("balwant rrr")
		feed = append(feed, post)

	}
	return feed, nil
}
