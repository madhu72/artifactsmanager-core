package models

import "time"

// ShareableLink represents a time-limited download link for artifacts or amendments
type ShareableLink struct {
	ID           string    `json:"id"`
	Token        string    `json:"token"`         // Unique token for the link
	ArtifactID   string    `json:"artifact_id"`   // ID of the artifact
	AmendmentID  string    `json:"amendment_id"`  // Optional: ID of specific amendment
	Version      int       `json:"version"`       // Version number (0 for current)
	CreatedBy    string    `json:"created_by"`    // User who created the link
	CreatedAt    time.Time `json:"created_at"`    // When link was created
	ExpiresAt    time.Time `json:"expires_at"`    // When link expires
	MaxDownloads int       `json:"max_downloads"` // Maximum number of downloads (0 = unlimited)
	DownloadCount int       `json:"download_count"` // Current download count
	IsActive     bool      `json:"is_active"`     // Whether link is still active
	Description  string    `json:"description"`   // Optional description
}

// CreateShareableLinkRequest represents the request to create a shareable link
type CreateShareableLinkRequest struct {
	ArtifactID   string `json:"artifact_id"`   // Will be set from URL param
	AmendmentID  string `json:"amendment_id"`  // Optional
	Version      int    `json:"version"`       // 0 for current version
	ExpiresIn    int64  `json:"expires_in"`    // Expiry in seconds from now
	MaxDownloads int    `json:"max_downloads"` // 0 for unlimited
	Description  string `json:"description"`   // Optional description
}

// IsExpired checks if the link has expired
func (sl *ShareableLink) IsExpired() bool {
	return time.Now().After(sl.ExpiresAt)
}

// IsMaxDownloadsReached checks if max downloads have been reached
func (sl *ShareableLink) IsMaxDownloadsReached() bool {
	return sl.MaxDownloads > 0 && sl.DownloadCount >= sl.MaxDownloads
}

// CanDownload checks if the link can still be used for downloads
func (sl *ShareableLink) CanDownload() bool {
	return sl.IsActive && !sl.IsExpired() && !sl.IsMaxDownloadsReached()
}
