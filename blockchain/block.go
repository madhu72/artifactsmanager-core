package blockchain

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/madhu72/artifactsmanager-core/models"
)

// CalculateHash generates the hash for a block
func CalculateHash(block *models.Block) string {
	timestamp := block.Timestamp.String()
	if block.HashVersion == 2 {
		// UTC and RFC3339Nano discard monotonic clock data and location names,
		// neither of which survives JSON persistence.
		timestamp = block.Timestamp.UTC().Format(time.RFC3339Nano)
	}
	record := fmt.Sprintf("%d%s%s%s%d%s%s%d%s%s%s%s",
		block.Index,
		timestamp,
		block.PreviousHash,
		block.ArtifactID,
		block.Version,
		block.Action,
		block.DocumentHash,
		block.Nonce,
		block.CreatorID,
		block.ActorID,
		block.Signature,
		block.ApprovalHash,
	)
	if block.HashVersion == 2 {
		record = "v2:" + record
	}

	// Add metadata to hash calculation
	if block.Metadata != nil {
		metadataBytes, _ := json.Marshal(block.Metadata)
		record += string(metadataBytes)
	}

	hash := sha256.Sum256([]byte(record))
	return hex.EncodeToString(hash[:])
}

// CreateGenesisBlock creates the first block in a blockchain for an artifact
func CreateGenesisBlock(artifactID, creatorID, documentHash string, metadata map[string]interface{}) *models.Block {
	block := &models.Block{
		HashVersion:  2,
		Index:        0,
		Timestamp:    time.Now(),
		PreviousHash: "0",
		Nonce:        0,
		ArtifactID:   artifactID,
		DocumentHash: documentHash,
		Version:      1,
		Action:       models.ActionCreate,
		CreatorID:    creatorID,
		ActorID:      creatorID,
		Signature:    "", // Will be set by service
		Metadata:     metadata,
		ApprovalHash: "",
	}

	block.Hash = CalculateHash(block)
	return block
}

// CreateBlock creates a new block for an existing blockchain
func CreateBlock(prevBlock *models.Block, action, actorID, documentHash, approvalHash string, metadata map[string]interface{}) *models.Block {
	var version int
	if action == models.ActionUpdate {
		version = prevBlock.Version + 1
	} else {
		version = prevBlock.Version
	}

	block := &models.Block{
		HashVersion:  2,
		Index:        prevBlock.Index + 1,
		Timestamp:    time.Now(),
		PreviousHash: prevBlock.Hash,
		Nonce:        0,
		ArtifactID:   prevBlock.ArtifactID,
		DocumentHash: documentHash,
		Version:      version,
		Action:       action,
		CreatorID:    prevBlock.CreatorID,
		ActorID:      actorID,
		Signature:    "", // Will be set by service
		Metadata:     metadata,
		ApprovalHash: approvalHash,
	}

	block.Hash = CalculateHash(block)
	return block
}

// MineBlock performs proof of work on a block (optional, lightweight implementation)
func MineBlock(block *models.Block, difficulty int) {
	target := ""
	for i := 0; i < difficulty; i++ {
		target += "0"
	}

	for {
		hash := CalculateHash(block)
		if hash[:difficulty] == target {
			block.Hash = hash
			break
		}
		block.Nonce++
	}
}

// ValidateBlock checks if a block is valid
func ValidateBlock(block *models.Block, prevBlock *models.Block) *models.BlockValidationResult {
	if block.HashVersion != 0 && block.HashVersion != 2 {
		return &models.BlockValidationResult{Valid: false, Reason: "Unsupported block hash version"}
	}
	// Genesis block validation
	if block.Index == 0 {
		if block.PreviousHash != "0" {
			return &models.BlockValidationResult{
				Valid:  false,
				Reason: "Genesis block must have previous hash of '0'",
			}
		}
		if block.Action != models.ActionCreate {
			return &models.BlockValidationResult{
				Valid:  false,
				Reason: "Genesis block must have CREATE action",
			}
		}
		if block.Version != 1 {
			return &models.BlockValidationResult{
				Valid:  false,
				Reason: "Genesis block must have version 1",
			}
		}
		// Validate hash
		calculatedHash := CalculateHash(block)
		if block.Hash != calculatedHash {
			return &models.BlockValidationResult{
				Valid:  false,
				Reason: "Invalid block hash",
			}
		}
		return &models.BlockValidationResult{Valid: true}
	}

	// Non-genesis block validation
	if prevBlock == nil {
		return &models.BlockValidationResult{
			Valid:  false,
			Reason: "Previous block is required for non-genesis blocks",
		}
	}

	// Check index sequence
	if block.Index != prevBlock.Index+1 {
		return &models.BlockValidationResult{
			Valid:  false,
			Reason: fmt.Sprintf("Invalid block index. Expected %d, got %d", prevBlock.Index+1, block.Index),
		}
	}

	// Check previous hash linkage
	if block.PreviousHash != prevBlock.Hash {
		return &models.BlockValidationResult{
			Valid:  false,
			Reason: "Previous hash does not match",
		}
	}

	// Check artifact ID consistency
	if block.ArtifactID != prevBlock.ArtifactID {
		return &models.BlockValidationResult{
			Valid:  false,
			Reason: "Artifact ID must remain consistent",
		}
	}

	// Check creator ID consistency
	if block.CreatorID != prevBlock.CreatorID {
		return &models.BlockValidationResult{
			Valid:  false,
			Reason: "Creator ID must remain consistent",
		}
	}

	// Validate version numbering
	if block.Action == models.ActionUpdate {
		if block.Version != prevBlock.Version+1 {
			return &models.BlockValidationResult{
				Valid:  false,
				Reason: fmt.Sprintf("Invalid version number. Expected %d, got %d", prevBlock.Version+1, block.Version),
			}
		}
	} else {
		if block.Version != prevBlock.Version {
			return &models.BlockValidationResult{
				Valid:  false,
				Reason: "Version should only increment on UPDATE actions",
			}
		}
	}

	// Validate timestamp
	if block.Timestamp.Before(prevBlock.Timestamp) {
		return &models.BlockValidationResult{
			Valid:  false,
			Reason: "Block timestamp cannot be before previous block",
		}
	}

	// Validate hash
	calculatedHash := CalculateHash(block)
	if block.Hash != calculatedHash {
		return &models.BlockValidationResult{
			Valid:  false,
			Reason: "Invalid block hash",
		}
	}

	return &models.BlockValidationResult{Valid: true}
}
