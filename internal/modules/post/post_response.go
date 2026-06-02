package post

import "time"

type PostResponse struct {
	ID          uint       `json:"id"`
	UserID      uint       `json:"user_id"`
	Title       string     `json:"title"`
	Slug        string     `json:"slug"`
	Content     string     `json:"content"`
	ImageURL    string     `json:"image_url"`
	Status      string     `json:"status"`
	PublishedAt *time.Time `json:"published_at"`
	CreatedAt   time.Time  `json:"created_at"`
}

func ToPostResponse(p Post) PostResponse {
	return PostResponse{ID: p.ID, UserID: p.UserID, Title: p.Title, Slug: p.Slug, Content: p.Content, ImageURL: p.ImageURL, Status: p.Status, PublishedAt: p.PublishedAt, CreatedAt: p.CreatedAt}
}

func ToPostResponses(posts []Post) []PostResponse {
	res := make([]PostResponse, len(posts))
	for i, p := range posts { res[i] = ToPostResponse(p) }
	return res
}
