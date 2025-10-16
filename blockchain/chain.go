package blockchain

import (
	"fmt"

	"github.com/madhu72/artifactsmanager-core/models"
)

// NewBlockchain creates a new blockchain with a genesis block
func NewBlockchain(artifactID, creatorID, documentHash string, metadata map[string]interface{}, difficulty int) *models.Blockchain {
	genesisBlock := CreateGenesisBlock(artifactID, creatorID, documentHash, metadata)

	// Apply mining if difficulty is set
	if difficulty > 0 {
		MineBlock(genesisBlock, difficulty)
	}

	return &models.Blockchain{
		ArtifactID:    artifactID,
		Blocks:        []*models.Block{genesisBlock},
		Difficulty:    difficulty,
		PendingBlocks: []*models.Block{},
	}
}

// AddBlock adds a new block to the blockchain
func AddBlock(bc *models.Blockchain, action, actorID, documentHash, approvalHash string, metadata map[string]interface{}) (*models.Block, error) {
	if len(bc.Blocks) == 0 {
		return nil, fmt.Errorf("blockchain has no blocks")
	}

	prevBlock := bc.Blocks[len(bc.Blocks)-1]
	newBlock := CreateBlock(prevBlock, action, actorID, documentHash, approvalHash, metadata)

	// Apply mining if difficulty is set
	if bc.Difficulty > 0 {
		MineBlock(newBlock, bc.Difficulty)
	}

	// Validate the new block
	validation := ValidateBlock(newBlock, prevBlock)
	if !validation.Valid {
		return nil, fmt.Errorf("block validation failed: %s", validation.Reason)
	}

	bc.Blocks = append(bc.Blocks, newBlock)
	return newBlock, nil
}

// ValidateChain validates the entire blockchain
func ValidateChain(bc *models.Blockchain) *models.BlockValidationResult {
	if len(bc.Blocks) == 0 {
		return &models.BlockValidationResult{
			Valid:  false,
			Reason: "Blockchain is empty",
		}
	}

	// Validate genesis block
	genesisBlock := bc.Blocks[0]
	validation := ValidateBlock(genesisBlock, nil)
	if !validation.Valid {
		return validation
	}

	// Validate subsequent blocks
	for i := 1; i < len(bc.Blocks); i++ {
		currentBlock := bc.Blocks[i]
		prevBlock := bc.Blocks[i-1]

		validation := ValidateBlock(currentBlock, prevBlock)
		if !validation.Valid {
			validation.Reason = fmt.Sprintf("Block %d validation failed: %s", i, validation.Reason)
			return validation
		}
	}

	return &models.BlockValidationResult{Valid: true}
}

// GetLatestBlock returns the last block in the chain
func GetLatestBlock(bc *models.Blockchain) *models.Block {
	if len(bc.Blocks) == 0 {
		return nil
	}
	return bc.Blocks[len(bc.Blocks)-1]
}

// GetBlockByIndex retrieves a block by its index
func GetBlockByIndex(bc *models.Blockchain, index int64) (*models.Block, error) {
	if index < 0 || int(index) >= len(bc.Blocks) {
		return nil, fmt.Errorf("block index %d out of range", index)
	}
	return bc.Blocks[index], nil
}

// GetBlockByVersion retrieves a block by version number
func GetBlockByVersion(bc *models.Blockchain, version int) (*models.Block, error) {
	for _, block := range bc.Blocks {
		if block.Version == version {
			return block, nil
		}
	}
	return nil, fmt.Errorf("block with version %d not found", version)
}

// GetBlocksByAction retrieves all blocks with a specific action
func GetBlocksByAction(bc *models.Blockchain, action string) []*models.Block {
	var blocks []*models.Block
	for _, block := range bc.Blocks {
		if block.Action == action {
			blocks = append(blocks, block)
		}
	}
	return blocks
}

// GetBlocksByActor retrieves all blocks created by a specific actor
func GetBlocksByActor(bc *models.Blockchain, actorID string) []*models.Block {
	var blocks []*models.Block
	for _, block := range bc.Blocks {
		if block.ActorID == actorID {
			blocks = append(blocks, block)
		}
	}
	return blocks
}

// GetVersionHistory returns all blocks that represent version changes (CREATE and UPDATE actions)
func GetVersionHistory(bc *models.Blockchain) []*models.Block {
	var versions []*models.Block
	for _, block := range bc.Blocks {
		if block.Action == models.ActionCreate || block.Action == models.ActionUpdate {
			versions = append(versions, block)
		}
	}
	return versions
}

// GetCurrentVersion returns the current version number
func GetCurrentVersion(bc *models.Blockchain) int {
	latestBlock := GetLatestBlock(bc)
	if latestBlock == nil {
		return 0
	}
	return latestBlock.Version
}

// AddPendingBlock adds a block to pending blocks (for amendments awaiting approval)
func AddPendingBlock(bc *models.Blockchain, block *models.Block) {
	bc.PendingBlocks = append(bc.PendingBlocks, block)
}

// RemovePendingBlock removes a pending block by index
func RemovePendingBlock(bc *models.Blockchain, index int) error {
	if index < 0 || index >= len(bc.PendingBlocks) {
		return fmt.Errorf("pending block index %d out of range", index)
	}
	bc.PendingBlocks = append(bc.PendingBlocks[:index], bc.PendingBlocks[index+1:]...)
	return nil
}

// ApprovePendingBlock moves a pending block to the main chain
func ApprovePendingBlock(bc *models.Blockchain, index int) (*models.Block, error) {
	if index < 0 || index >= len(bc.PendingBlocks) {
		return nil, fmt.Errorf("pending block index %d out of range", index)
	}

	pendingBlock := bc.PendingBlocks[index]
	prevBlock := GetLatestBlock(bc)

	// Re-validate and update the block
	pendingBlock.Index = prevBlock.Index + 1
	pendingBlock.PreviousHash = prevBlock.Hash
	pendingBlock.Hash = CalculateHash(pendingBlock)

	// Apply mining if difficulty is set
	if bc.Difficulty > 0 {
		MineBlock(pendingBlock, bc.Difficulty)
	}

	// Validate the block
	validation := ValidateBlock(pendingBlock, prevBlock)
	if !validation.Valid {
		return nil, fmt.Errorf("pending block validation failed: %s", validation.Reason)
	}

	// Add to main chain and remove from pending
	bc.Blocks = append(bc.Blocks, pendingBlock)
	RemovePendingBlock(bc, index)

	return pendingBlock, nil
}

// GetChainStats returns statistics about the blockchain
func GetChainStats(bc *models.Blockchain) map[string]interface{} {
	stats := make(map[string]interface{})
	stats["artifact_id"] = bc.ArtifactID
	stats["total_blocks"] = len(bc.Blocks)
	stats["current_version"] = GetCurrentVersion(bc)
	stats["difficulty"] = bc.Difficulty
	stats["pending_blocks"] = len(bc.PendingBlocks)

	// Count actions
	actionCounts := make(map[string]int)
	for _, block := range bc.Blocks {
		actionCounts[block.Action]++
	}
	stats["action_counts"] = actionCounts

	// Latest block info
	latestBlock := GetLatestBlock(bc)
	if latestBlock != nil {
		stats["latest_block_index"] = latestBlock.Index
		stats["latest_block_hash"] = latestBlock.Hash
		stats["latest_block_timestamp"] = latestBlock.Timestamp
	}

	return stats
}
