package repositories

import "github.com/madhu72/artifactsmanager-core/models"

// BlockchainRepository defines the interface for blockchain data operations
type BlockchainRepository interface {
	// SaveBlock saves a block to the blockchain
	SaveBlock(artifactID string, block *models.Block) error

	// GetBlock retrieves a specific block by artifact ID and block index
	GetBlock(artifactID string, index int64) (*models.Block, error)

	// GetChain retrieves the complete blockchain for an artifact
	GetChain(artifactID string) (*models.Blockchain, error)

	// GetLatestBlock retrieves the most recent block for an artifact
	GetLatestBlock(artifactID string) (*models.Block, error)

	// GetBlockCount returns the number of blocks in an artifact's chain
	GetBlockCount(artifactID string) (int64, error)

	// SaveChain saves the entire blockchain
	SaveChain(blockchain *models.Blockchain) error

	// DeleteChain removes an artifact's entire blockchain
	DeleteChain(artifactID string) error

	// GetAllBlocks retrieves all blocks for an artifact
	GetAllBlocks(artifactID string) ([]*models.Block, error)
}
