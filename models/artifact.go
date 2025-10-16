package models

import "time"

type Artifact struct {
	ID             string                 `json:"id"`
	Name           string                 `json:"name"`
	Description    string                 `json:"description"`
	Type           string                 `json:"type"` // code, doc, image, audio, video, pdf, etc.
	CreatorID      string                 `json:"creator_id"`
	CurrentHash    string                 `json:"current_hash"`
	CurrentVersion int                    `json:"current_version"`
	FilePath       string                 `json:"file_path"`
	FileSize       int64                  `json:"file_size"`
	MimeType       string                 `json:"mime_type"`
	ChainID        string                 `json:"chain_id"` // Blockchain identifier
	CreatedAt      time.Time              `json:"created_at"`
	UpdatedAt      time.Time              `json:"updated_at"`
	Tags           []string               `json:"tags"`
	Metadata       map[string]interface{} `json:"metadata"`
}

type CreateArtifactRequest struct {
	Name        string                 `json:"name" binding:"required"`
	Description string                 `json:"description"`
	Type        string                 `json:"type" binding:"required"`
	Tags        []string               `json:"tags"`
	Metadata    map[string]interface{} `json:"metadata"`
}

type UpdateArtifactMetadataRequest struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Tags        []string               `json:"tags"`
	Metadata    map[string]interface{} `json:"metadata"`
}

type ArtifactListResponse struct {
	Artifacts []Artifact `json:"artifacts"`
	Total     int        `json:"total"`
}
