package blockchain

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/madhu72/artifactsmanager-core/models"
)

func roundTrip(t *testing.T, chain *models.Blockchain) *models.Blockchain {
	t.Helper()
	data, err := json.Marshal(chain)
	if err != nil {
		t.Fatal(err)
	}
	var loaded models.Blockchain
	if err := json.Unmarshal(data, &loaded); err != nil {
		t.Fatal(err)
	}
	return &loaded
}

func TestChainValidAfterJSONPersistence(t *testing.T) {
	for _, difficulty := range []int{0, 2} {
		chain := NewBlockchain("artifact", "owner", "original", map[string]interface{}{"size": int64(42), "name": "sample"}, difficulty)
		chain = roundTrip(t, chain)
		for _, action := range []string{models.ActionUpdate, models.ActionShare, models.ActionRevoke} {
			if _, err := AddBlock(chain, action, "owner", "updated", "", map[string]interface{}{"count": 3}); err != nil {
				t.Fatal(err)
			}
			chain = roundTrip(t, chain)
			if result := VerifyChainIntegrity(chain); !result.Valid {
				t.Fatalf("after %s at difficulty %d: %s", action, difficulty, result.Reason)
			}
		}
		chain.Blocks[1].DocumentHash = "tampered"
		if ValidateChain(chain).Valid {
			t.Fatal("tampered document hash was accepted")
		}
	}
}

func TestCanonicalHashIgnoresTimeLocationAndMonotonicClock(t *testing.T) {
	block := CreateGenesisBlock("artifact", "owner", "hash", nil)
	before := block.Hash
	block.Timestamp = block.Timestamp.In(time.FixedZone("IST", 19800))
	if CalculateHash(block) != before {
		t.Fatal("location changed hash")
	}
	block.Timestamp = block.Timestamp.UTC()
	if CalculateHash(block) != before {
		t.Fatal("removing monotonic data changed hash")
	}
	block.HashVersion = 0
	if ValidateBlock(block, nil).Valid {
		t.Fatal("changing hash version was accepted")
	}
}

func TestLegacyBlocksRemainVerifiableWithoutRehashing(t *testing.T) {
	block := CreateGenesisBlock("legacy", "owner", "hash", nil)
	block.HashVersion = 0
	block.Timestamp = time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC)
	block.Hash = CalculateHash(block)
	chain := roundTrip(t, &models.Blockchain{ArtifactID: "legacy", Blocks: []*models.Block{block}})
	if !ValidateChain(chain).Valid {
		t.Fatal("valid legacy block was rejected")
	}
	if _, err := AddBlock(chain, models.ActionUpdate, "owner", "new", "", nil); err != nil {
		t.Fatal(err)
	}
	if !ValidateChain(roundTrip(t, chain)).Valid {
		t.Fatal("mixed legacy and canonical chain was rejected")
	}
	chain.Blocks[0].Hash = "unverifiable-legacy-hash"
	if ValidateChain(chain).Valid {
		t.Fatal("broken legacy data was silently accepted")
	}
}
