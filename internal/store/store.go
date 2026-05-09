package store

import (
	"sync"
	"github.com/Edx0n/unsplash-proxy-api-app/internal/models"
)

var (
	mu     sync.RWMutex
	Images = map[string]models.Image{
		"1": {ID: "1", URL: "https://images.unsplash.com/photo-1", Format: "webp", Width: 800, Height: 600},
		"2": {ID: "2", URL: "https://images.unsplash.com/photo-2", Format: "jpg", Width: 1920, Height: 1080},
	}
)