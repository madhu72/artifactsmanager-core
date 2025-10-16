package repositories

import "github.com/madhu72/artifactsmanager-core/models"

// AmendmentRepository defines the interface for amendment data operations
type AmendmentRepository interface {
	// Create stores a new amendment
	Create(amendment *models.Amendment) error

	// GetByID retrieves an amendment by ID
	GetByID(id string) (*models.Amendment, error)

	// GetByArtifact retrieves all amendments for an artifact
	GetByArtifact(artifactID string) ([]*models.Amendment, error)

	// GetByProposer retrieves all amendments proposed by a user
	GetByProposer(proposerID string) ([]*models.Amendment, error)

	// GetPendingByArtifact retrieves pending amendments for an artifact
	GetPendingByArtifact(artifactID string) ([]*models.Amendment, error)

	// Update updates an existing amendment
	Update(amendment *models.Amendment) error

	// Delete removes an amendment
	Delete(id string) error

	// GetByStatus retrieves amendments by status
	GetByStatus(artifactID string, status string) ([]*models.Amendment, error)
}
