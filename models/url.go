package models

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"strings"
	"sync"
	"time"

	"example.com/mod/database"
)

type URL struct {
	ID          int       `json:"id"`
	ShortCode   string    `json:"short_code"`
	OriginalURL string    `json:"original_url"`
	Clicks      int       `json:"clicks"`
	CreatedAt   time.Time `json:"created_at"`
}

var (
	ErrURLNotFound = errors.New("url not found")
	ErrInvalidURL  = errors.New("invalid url")
	ErrCodeExists  = errors.New("code already exists")
	generateMutex  sync.Mutex
)

// GenerateShortCode creates a unique 6-character code
func GenerateShortCode() (string, error) {
	generateMutex.Lock()
	defer generateMutex.Unlock()

	const maxAttempts = 10
	for i := 0; i < maxAttempts; i++ {
		code := generateRandomCode(6)
		if !CodeExists(code) {
			return code, nil
		}
	}
	return "", errors.New("failed to generate unique code")
}

func generateRandomCode(length int) string {
	b := make([]byte, length)
	rand.Read(b)
	code := base64.URLEncoding.EncodeToString(b)
	// Remove special characters and take first 'length' chars
	code = strings.ReplaceAll(code, "-", "")
	code = strings.ReplaceAll(code, "_", "")
	if len(code) > length {
		code = code[:length]
	}
	return code
}

// CodeExists checks if a short code already exists
func CodeExists(code string) bool {
	var exists bool
	database.DB.QueryRow(
		context.Background(),
		`SELECT EXISTS(SELECT 1 FROM urls WHERE short_code = $1)`,
		code,
	).Scan(&exists)
	return exists
}

// CreateURL creates a new shortened URL
func CreateURL(originalURL string) (*URL, error) {
	shortCode, err := GenerateShortCode()
	if err != nil {
		return nil, err
	}

	var url URL
	err = database.DB.QueryRow(
		context.Background(),
		`INSERT INTO urls (short_code, original_url) 
		 VALUES ($1, $2) 
		 RETURNING id, short_code, original_url, clicks, created_at`,
		shortCode, originalURL,
	).Scan(&url.ID, &url.ShortCode, &url.OriginalURL, &url.Clicks, &url.CreatedAt)

	if err != nil {
		return nil, err
	}
	return &url, nil
}

// CreateURLWithCode creates a URL with a custom short code
func CreateURLWithCode(originalURL, customCode string) (*URL, error) {
	generateMutex.Lock()
	defer generateMutex.Unlock()

	if CodeExists(customCode) {
		return nil, ErrCodeExists
	}

	var url URL
	err := database.DB.QueryRow(
		context.Background(),
		`INSERT INTO urls (short_code, original_url) 
		 VALUES ($1, $2) 
		 RETURNING id, short_code, original_url, clicks, created_at`,
		customCode, originalURL,
	).Scan(&url.ID, &url.ShortCode, &url.OriginalURL, &url.Clicks, &url.CreatedAt)

	if err != nil {
		return nil, err
	}
	return &url, nil
}

// GetURLByCode retrieves a URL by its short code
func GetURLByCode(code string) (*URL, error) {
	var url URL
	err := database.DB.QueryRow(
		context.Background(),
		`SELECT id, short_code, original_url, clicks, created_at 
		 FROM urls WHERE short_code = $1`,
		code,
	).Scan(&url.ID, &url.ShortCode, &url.OriginalURL, &url.Clicks, &url.CreatedAt)

	if err != nil {
		return nil, ErrURLNotFound
	}
	return &url, nil
}

// IncrementClicks increases the click count atomically
func IncrementClicks(code string) error {
	_, err := database.DB.Exec(
		context.Background(),
		`UPDATE urls SET clicks = clicks + 1 WHERE short_code = $1`,
		code,
	)
	return err
}

// GetRecentURLs returns the most recent URLs
func GetRecentURLs(limit int) ([]URL, error) {
	rows, err := database.DB.Query(
		context.Background(),
		`SELECT id, short_code, original_url, clicks, created_at 
		 FROM urls ORDER BY created_at DESC LIMIT $1`,
		limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var urls []URL
	for rows.Next() {
		var url URL
		err := rows.Scan(&url.ID, &url.ShortCode, &url.OriginalURL, &url.Clicks, &url.CreatedAt)
		if err != nil {
			return nil, err
		}
		urls = append(urls, url)
	}
	return urls, nil
}

// GetStats returns total URLs and clicks
func GetStats() (totalURLs, totalClicks int, err error) {
	err = database.DB.QueryRow(
		context.Background(),
		`SELECT COUNT(*), COALESCE(SUM(clicks), 0) FROM urls`,
	).Scan(&totalURLs, &totalClicks)
	return
}

// DeleteURL removes a URL by code
func DeleteURL(code string) error {
	result, err := database.DB.Exec(
		context.Background(),
		`DELETE FROM urls WHERE short_code = $1`,
		code,
	)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrURLNotFound
	}
	return nil
}
