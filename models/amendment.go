package models

import "time"

type Amendment struct {
	ID          string    `json:"id"`
	ArtifactID  string    `json:"artifact_id"`
	ProposerID  string    `json:"proposer_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	FilePath    string    `json:"file_path"` // Path to proposed version
	FileHash    string    `json:"file_hash"`
	Status      string    `json:"status"` // PENDING, APPROVED, REJECTED
	CreatedAt   time.Time `json:"created_at"`
	ReviewedAt  *time.Time `json:"reviewed_at,omitempty"`
	ReviewedBy  string    `json:"reviewed_by,omitempty"`
}

type ProposeAmendmentRequest struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description"`
}

type ReviewAmendmentRequest struct {
	Status string `json:"status" binding:"required"` // APPROVED or REJECTED
}

// Amendment statuses
const (
	AmendmentPending  = "PENDING"
	AmendmentApproved = "APPROVED"
	AmendmentRejected = "REJECTED"
)
