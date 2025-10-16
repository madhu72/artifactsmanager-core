package repositories

import "github.com/madhu72/artifactsmanager-core/models"

// PermissionRepository defines the interface for permission data operations
type PermissionRepository interface {
	// Create stores a new permission
	Create(permission *models.ArtifactPermission) error

	// GetByID retrieves a permission by ID
	GetByID(id string) (*models.ArtifactPermission, error)

	// GetByArtifactAndUser retrieves a permission for a specific artifact and user
	GetByArtifactAndUser(artifactID, userID string) (*models.ArtifactPermission, error)

	// GetByArtifact retrieves all permissions for an artifact
	GetByArtifact(artifactID string) ([]*models.ArtifactPermission, error)

	// GetByUser retrieves all permissions for a user (artifacts shared with them)
	GetByUser(userID string) ([]*models.ArtifactPermission, error)

	// Update updates an existing permission
	Update(permission *models.ArtifactPermission) error

	// Delete removes a permission
	Delete(id string) error

	// DeleteByArtifactAndUser removes a specific user's permission for an artifact
	DeleteByArtifactAndUser(artifactID, userID string) error

	// GetByGroup retrieves all permissions for a group
	GetByGroup(groupID string) ([]*models.ArtifactPermission, error)
}
