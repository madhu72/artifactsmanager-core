package models

import "time"

type ReactionType string

const (
	ReactionLike    ReactionType = "LIKE"
	ReactionDislike ReactionType = "DISLIKE"
	ReactionStar    ReactionType = "STAR"
)

type Reaction struct {
	ID         string       `json:"id"`
	ArtifactID string       `json:"artifact_id"`
	UserID     string       `json:"user_id"`
	Type       ReactionType `json:"type"`
	CreatedAt  time.Time    `json:"created_at"`
}

type CreateReactionRequest struct {
	Type ReactionType `json:"type" binding:"required"`
}

type ReactionSummary struct {
	ArtifactID   string           `json:"artifact_id"`
	Likes        int              `json:"likes"`
	Dislikes     int              `json:"dislikes"`
	Stars        int              `json:"stars"`
	UserReaction *ReactionType    `json:"user_reaction"` // Current user's reaction
	Reactions    map[string]int   `json:"reactions"`     // Type -> Count
}
