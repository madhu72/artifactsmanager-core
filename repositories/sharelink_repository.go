package repositories

import "github.com/madhu72/artifactsmanager-core/models"

// ShareableLinkRepository defines the interface for shareable link data operations
type ShareableLinkRepository interface {
	// Create stores a new shareable link
	Create(link *models.ShareableLink) error

	// GetByID retrieves a shareable link by ID
	GetByID(id string) (*models.ShareableLink, error)

	// GetByToken retrieves a shareable link by its token
	GetByToken(token string) (*models.ShareableLink, error)

	// GetByArtifact retrieves all shareable links for an artifact
	GetByArtifact(artifactID string) ([]*models.ShareableLink, error)

	// GetByCreator retrieves all shareable links created by a user
	GetByCreator(creatorID string) ([]*models.ShareableLink, error)

	// GetActiveByArtifact retrieves all active (not revoked, not expired) links for an artifact
	GetActiveByArtifact(artifactID string) ([]*models.ShareableLink, error)

	// Update updates an existing shareable link
	Update(link *models.ShareableLink) error

	// Delete removes a shareable link
	Delete(id string) error

	// DeleteByArtifact removes all shareable links for an artifact
	DeleteByArtifact(artifactID string) error

	// IncrementDownloadCount increments the download count for a link
	IncrementDownloadCount(id string) error

	// GetByAmendment retrieves all shareable links for an amendment
	GetByAmendment(amendmentID string) ([]*models.ShareableLink, error)
}
