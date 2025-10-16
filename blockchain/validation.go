package blockchain

import (
	"fmt"

	"github.com/madhu72/artifactsmanager-core/models"
)

// VerifyChainIntegrity performs a comprehensive integrity check on a blockchain
func VerifyChainIntegrity(bc *models.Blockchain) *models.BlockValidationResult {
	// Basic chain validation
	validation := ValidateChain(bc)
	if !validation.Valid {
		return validation
	}

	// Additional integrity checks
	if err := checkChainConsistency(bc); err != nil {
		return &models.BlockValidationResult{
			Valid:  false,
			Reason: err.Error(),
		}
	}

	return &models.BlockValidationResult{Valid: true}
}

// checkChainConsistency performs additional consistency checks
func checkChainConsistency(bc *models.Blockchain) error {
	if len(bc.Blocks) == 0 {
		return fmt.Errorf("blockchain is empty")
	}

	// Check artifact ID consistency across all blocks
	artifactID := bc.Blocks[0].ArtifactID
	if bc.ArtifactID != artifactID {
		return fmt.Errorf("blockchain artifact ID does not match blocks")
	}

	// Check creator consistency
	creatorID := bc.Blocks[0].CreatorID
	for i, block := range bc.Blocks {
		if block.ArtifactID != artifactID {
			return fmt.Errorf("block %d has inconsistent artifact ID", i)
		}
		if block.CreatorID != creatorID {
			return fmt.Errorf("block %d has inconsistent creator ID", i)
		}
	}

	// Check version progression
	versionMap := make(map[int]bool)
	for i, block := range bc.Blocks {
		if block.Action == models.ActionCreate || block.Action == models.ActionUpdate {
			if versionMap[block.Version] {
				return fmt.Errorf("block %d has duplicate version number %d", i, block.Version)
			}
			versionMap[block.Version] = true
		}
	}

	// Verify genesis block
	genesisBlock := bc.Blocks[0]
	if genesisBlock.Index != 0 {
		return fmt.Errorf("genesis block must have index 0")
	}
	if genesisBlock.Action != models.ActionCreate {
		return fmt.Errorf("genesis block must have CREATE action")
	}
	if genesisBlock.Version != 1 {
		return fmt.Errorf("genesis block must have version 1")
	}

	return nil
}

// CompareDocumentHash checks if a document hash matches a specific block
func CompareDocumentHash(block *models.Block, documentHash string) bool {
	return block.DocumentHash == documentHash
}

// VerifyDocumentIntegrity checks if a document's hash matches the blockchain record
func VerifyDocumentIntegrity(bc *models.Blockchain, version int, documentHash string) *models.BlockValidationResult {
	block, err := GetBlockByVersion(bc, version)
	if err != nil {
		return &models.BlockValidationResult{
			Valid:  false,
			Reason: fmt.Sprintf("Version %d not found in blockchain", version),
		}
	}

	if !CompareDocumentHash(block, documentHash) {
		return &models.BlockValidationResult{
			Valid:  false,
			Reason: fmt.Sprintf("Document hash mismatch for version %d. Expected: %s, Got: %s", version, block.DocumentHash, documentHash),
		}
	}

	return &models.BlockValidationResult{Valid: true}
}

// DetectTampering checks for any signs of tampering in the blockchain
func DetectTampering(bc *models.Blockchain) []string {
	var issues []string

	// Validate each block
	for i := 0; i < len(bc.Blocks); i++ {
		var validation *models.BlockValidationResult
		if i == 0 {
			validation = ValidateBlock(bc.Blocks[i], nil)
		} else {
			validation = ValidateBlock(bc.Blocks[i], bc.Blocks[i-1])
		}

		if !validation.Valid {
			issues = append(issues, fmt.Sprintf("Block %d: %s", i, validation.Reason))
		}
	}

	// Check for hash mismatches
	for i, block := range bc.Blocks {
		recalculatedHash := CalculateHash(block)
		if block.Hash != recalculatedHash {
			issues = append(issues, fmt.Sprintf("Block %d: Hash mismatch detected", i))
		}
	}

	// Check for broken chain linkage
	for i := 1; i < len(bc.Blocks); i++ {
		if bc.Blocks[i].PreviousHash != bc.Blocks[i-1].Hash {
			issues = append(issues, fmt.Sprintf("Block %d: Chain linkage broken", i))
		}
	}

	return issues
}

// ValidateActionPermission checks if an action is allowed based on actor role
func ValidateActionPermission(block *models.Block, actorIsCreator bool) error {
	switch block.Action {
	case models.ActionCreate:
		// Only valid for genesis block
		if block.Index != 0 {
			return fmt.Errorf("CREATE action only allowed for genesis block")
		}
	case models.ActionUpdate:
		// Updates must be approved by creator or come from creator
		if block.Index > 0 && !actorIsCreator && block.ApprovalHash == "" {
			return fmt.Errorf("UPDATE action requires creator approval")
		}
	case models.ActionShare, models.ActionComment:
		// These actions don't modify the document, so no special permission needed
		// beyond having access to the artifact
	default:
		return fmt.Errorf("unknown action: %s", block.Action)
	}
	return nil
}

// GetChainDiagnostics returns detailed diagnostic information about the blockchain
func GetChainDiagnostics(bc *models.Blockchain) map[string]interface{} {
	diagnostics := make(map[string]interface{})

	// Basic validation
	validation := ValidateChain(bc)
	diagnostics["is_valid"] = validation.Valid
	if !validation.Valid {
		diagnostics["validation_error"] = validation.Reason
	}

	// Tampering detection
	tamperingIssues := DetectTampering(bc)
	diagnostics["tampering_detected"] = len(tamperingIssues) > 0
	if len(tamperingIssues) > 0 {
		diagnostics["tampering_issues"] = tamperingIssues
	}

	// Chain statistics
	diagnostics["stats"] = GetChainStats(bc)

	// Integrity check
	integrityResult := VerifyChainIntegrity(bc)
	diagnostics["integrity_check"] = integrityResult.Valid
	if !integrityResult.Valid {
		diagnostics["integrity_error"] = integrityResult.Reason
	}

	return diagnostics
}
