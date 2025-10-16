package repositories

import "github.com/madhu72/artifactsmanager-core/models"

// ReactionRepository defines the interface for reaction data operations
type ReactionRepository interface {
	// Create stores a new reaction
	Create(reaction *models.Reaction) error

	// GetByID retrieves a reaction by ID
	GetByID(id string) (*models.Reaction, error)

	// GetByArtifactAndUser retrieves a user's reaction to an artifact
	GetByArtifactAndUser(artifactID, userID string) (*models.Reaction, error)

	// GetByArtifact retrieves all reactions for an artifact
	GetByArtifact(artifactID string) ([]*models.Reaction, error)

	// GetByUser retrieves all reactions by a user
	GetByUser(userID string) ([]*models.Reaction, error)

	// GetCountByType returns the count of each reaction type for an artifact
	GetCountByType(artifactID string) (map[string]int, error)

	// Update updates an existing reaction
	Update(reaction *models.Reaction) error

	// Delete removes a reaction
	Delete(id string) error

	// DeleteByArtifactAndUser removes a user's reaction to an artifact
	DeleteByArtifactAndUser(artifactID, userID string) error

	// DeleteByArtifact removes all reactions for an artifact
	DeleteByArtifact(artifactID string) error
}
