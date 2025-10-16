package repositories

import "github.com/madhu72/artifactsmanager-core/models"

// UserRepository defines the interface for user data operations
type UserRepository interface {
	// Create stores a new user
	Create(user *models.User) error

	// GetByID retrieves a user by ID
	GetByID(id string) (*models.User, error)

	// GetByUsername retrieves a user by username
	GetByUsername(username string) (*models.User, error)

	// GetByEmail retrieves a user by email
	GetByEmail(email string) (*models.User, error)

	// Update updates an existing user
	Update(user *models.User) error

	// Delete removes a user
	Delete(id string) error

	// List retrieves users with pagination
	List(limit, offset int) ([]*models.User, error)
}
