package repository

import (
	"database/sql"
	"errors"

	"github.com/muttaqinrizal/url-shortener/internal/model"
)

type URLRepository interface {
	Create(shortCode, originalURL string) error
	GetByShortCode(shortCode string) (*model.URL, error)
	IncrementClicks(shortCode string) error
}

type urlRepository struct {
	db *sql.DB
}

func NewURLRepository(db *sql.DB) URLRepository {
	return &urlRepository{db: db}
}

func (r *urlRepository) Create(shortCode, originalURL string) error {
	query := `INSERT INTO urls (short_code, original_url) VALUES (?, ?)`
	_, err := r.db.Exec(query, shortCode, originalURL)
	return err
}

func (r *urlRepository) GetByShortCode(shortCode string) (*model.URL, error) {
	query := `SELECT id, short_code, original_url, clicks, created_at FROM urls WHERE short_code = ?`
	row := r.db.QueryRow(query, shortCode)

	var url model.URL
	err := row.Scan(&url.ID, &url.ShortCode, &url.OriginalURL, &url.Clicks, &url.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("url not found")
		}
		return nil, err
	}

	return &url, nil
}

func (r *urlRepository) IncrementClicks(shortCode string) error {
	query := `UPDATE urls SET clicks = clicks + 1 WHERE short_code = ?`
	_, err := r.db.Exec(query, shortCode)
	return err
}
