package dto

type EventRequest struct {
	UserID   int `json:"user_id"`
	AuthorID int `json:"author_id"`
}
