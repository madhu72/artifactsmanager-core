package repositories

import "github.com/madhu72/artifactsmanager-core/models"

// CommentRepository defines the interface for comment data operations
type CommentRepository interface {
	// Create stores a new comment
	Create(comment *models.Comment) error

	// GetByID retrieves a comment by ID
	GetByID(id string) (*models.Comment, error)

	// GetByArtifact retrieves all comments for an artifact
	GetByArtifact(artifactID string) ([]*models.Comment, error)

	// GetByUser retrieves all comments by a user
	GetByUser(userID string) ([]*models.Comment, error)

	// GetReplies retrieves all replies to a comment
	GetReplies(parentID string) ([]*models.Comment, error)

	// Update updates an existing comment
	Update(comment *models.Comment) error

	// Delete removes a comment
	Delete(id string) error

	// DeleteByArtifact removes all comments for an artifact
	DeleteByArtifact(artifactID string) error
}
