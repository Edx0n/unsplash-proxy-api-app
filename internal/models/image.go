package models

type Image struct {
	ID     string `json:"id"`
	URL    string `json:"url"`
	Format string `json:"format"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

type Stats struct {
	TotalImages int `json:"total_images"`
}