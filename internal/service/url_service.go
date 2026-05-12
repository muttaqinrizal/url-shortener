package service

import (
	"errors"
	"math/rand"
	"net/url"
	"time"

	"github.com/muttaqinrizal/url-shortener/internal/model"
	"github.com/muttaqinrizal/url-shortener/internal/repository"
)

const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
const shortCodeLength = 6

type URLService interface {
	ShortenURL(originalURL string) (*model.URL, error)
	GetOriginalURL(shortCode string) (string, error)
	GetURLStats(shortCode string) (*model.URL, error)
}

type urlService struct {
	repo repository.URLRepository
}

func NewURLService(repo repository.URLRepository) URLService {
	// Initialize random seed
	rand.Seed(time.Now().UnixNano())
	return &urlService{repo: repo}
}

func (s *urlService) generateShortCode() string {
	b := make([]byte, shortCodeLength)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}

func isValidURL(str string) bool {
	u, err := url.ParseRequestURI(str)
	return err == nil && u.Scheme != "" && u.Host != ""
}

func (s *urlService) ShortenURL(originalURL string) (*model.URL, error) {
	if !isValidURL(originalURL) {
		return nil, errors.New("invalid url format")
	}

	// Try generating a unique short code
	var shortCode string
	maxRetries := 5

	for i := 0; i < maxRetries; i++ {
		shortCode = s.generateShortCode()
		err := s.repo.Create(shortCode, originalURL)
		if err == nil {
			// Successfully created
			return s.repo.GetByShortCode(shortCode)
		}
		// If error is due to unique constraint, it will retry
	}

	return nil, errors.New("failed to generate unique short code")
}

func (s *urlService) GetOriginalURL(shortCode string) (string, error) {
	urlData, err := s.repo.GetByShortCode(shortCode)
	if err != nil {
		return "", err
	}

	// Increment clicks asynchronously to not block the redirect
	go func() {
		_ = s.repo.IncrementClicks(shortCode)
	}()

	return urlData.OriginalURL, nil
}

func (s *urlService) GetURLStats(shortCode string) (*model.URL, error) {
	return s.repo.GetByShortCode(shortCode)
}
