package repositories

import "github.com/madhu72/artifactsmanager-core/models"

// ArtifactRepository defines the interface for artifact data operations
type ArtifactRepository interface {
	// Create stores a new artifact
	Create(artifact *models.Artifact) error

	// GetByID retrieves an artifact by ID
	GetByID(id string) (*models.Artifact, error)

	// GetByCreator retrieves all artifacts created by a specific user
	GetByCreator(creatorID string) ([]*models.Artifact, error)

	// Update updates an existing artifact
	Update(artifact *models.Artifact) error

	// Delete removes an artifact
	Delete(id string) error

	// List retrieves artifacts with pagination
	List(limit, offset int) ([]*models.Artifact, error)

	// Search searches artifacts by query and filters
	Search(query string, filters map[string]interface{}) ([]*models.Artifact, error)

	// GetByChainID retrieves an artifact by its blockchain ID
	GetByChainID(chainID string) (*models.Artifact, error)
}
