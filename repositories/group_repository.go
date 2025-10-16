package repositories

import "github.com/madhu72/artifactsmanager-core/models"

// GroupRepository defines the interface for group data operations
type GroupRepository interface {
	// Create stores a new group
	Create(group *models.Group) error

	// GetByID retrieves a group by ID
	GetByID(id string) (*models.Group, error)

	// GetByCreator retrieves all groups created by a user
	GetByCreator(creatorID string) ([]*models.Group, error)

	// GetByMember retrieves all groups a user is a member of
	GetByMember(userID string) ([]*models.Group, error)

	// Update updates an existing group
	Update(group *models.Group) error

	// Delete removes a group
	Delete(id string) error

	// AddMember adds a user to a group
	AddMember(groupID, userID string) error

	// RemoveMember removes a user from a group
	RemoveMember(groupID, userID string) error

	// IsMember checks if a user is a member of a group
	IsMember(groupID, userID string) (bool, error)

	// List retrieves groups with pagination
	List(limit, offset int) ([]*models.Group, error)
}
