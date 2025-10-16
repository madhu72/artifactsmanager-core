package models

import "time"

type Comment struct {
	ID         string    `json:"id"`
	ArtifactID string    `json:"artifact_id"`
	UserID     string    `json:"user_id"`
	Username   string    `json:"username"` // Denormalized for convenience
	Content    string    `json:"content"`
	ParentID   string    `json:"parent_id"` // For threaded comments
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type CreateCommentRequest struct {
	Content  string `json:"content" binding:"required"`
	ParentID string `json:"parent_id"` // Optional for replies
}

type UpdateCommentRequest struct {
	Content string `json:"content" binding:"required"`
}
