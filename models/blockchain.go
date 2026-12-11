package models

import "time"

type Block struct {
	Index        int64     `json:"index"`                  // Block number in chain
	Timestamp    time.Time `json:"timestamp"`              // Block creation time
	PreviousHash string    `json:"previous_hash"`          // Hash of previous block
	Hash         string    `json:"hash"`                   // Current block hash
	HashVersion  int       `json:"hash_version,omitempty"` // 0: legacy; 2: canonical UTC timestamp
	Nonce        int64     `json:"nonce"`                  // Proof of work nonce

	// Document-specific data
	ArtifactID   string `json:"artifact_id"`   // Unique artifact identifier
	DocumentHash string `json:"document_hash"` // SHA-256 checksum of document
	Version      int    `json:"version"`       // Version number
	Action       string `json:"action"`        // CREATE, UPDATE, SHARE, COMMENT

	// Ownership & Authorization
	CreatorID string `json:"creator_id"` // Original creator user ID
	ActorID   string `json:"actor_id"`   // User who performed this action
	Signature string `json:"signature"`  // Digital signature of actor

	// Metadata
	Metadata     map[string]interface{} `json:"metadata"`
	ApprovalHash string                 `json:"approval_hash"` // Hash of approval if amendment
}

type Blockchain struct {
	ArtifactID    string   `json:"artifact_id"`
	Blocks        []*Block `json:"blocks"`
	Difficulty    int      `json:"difficulty"`
	PendingBlocks []*Block `json:"pending_blocks,omitempty"`
}

type BlockValidationResult struct {
	Valid  bool   `json:"valid"`
	Reason string `json:"reason,omitempty"`
}

// Block actions
const (
	ActionCreate  = "CREATE"
	ActionUpdate  = "UPDATE"
	ActionShare   = "SHARE"
	ActionRevoke  = "REVOKE"
	ActionComment = "COMMENT"
)
