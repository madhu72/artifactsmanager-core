package models

import "time"

type ArtifactPermission struct {
	ID         string    `json:"id"`
	ArtifactID string    `json:"artifact_id"`
	UserID     string    `json:"user_id"`
	GroupID    string    `json:"group_id"` // Optional
	Permission string    `json:"permission"` // VIEW, COMMENT, PROPOSE_CHANGE
	GrantedBy  string    `json:"granted_by"`
	GrantedAt  time.Time `json:"granted_at"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty"` // Optional
}

type ShareArtifactRequest struct {
	UserIDs    []string   `json:"user_ids"`
	GroupIDs   []string   `json:"group_ids"`
	Permission string     `json:"permission" binding:"required"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty"`
}

// Permission levels
const (
	PermissionView          = "VIEW"
	PermissionComment       = "COMMENT"
	PermissionProposeChange = "PROPOSE_CHANGE"
)
