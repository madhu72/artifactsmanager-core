# Artifacts Manager Core Library

[![Go Version](https://img.shields.io/badge/Go-1.25+-blue.svg)](https://golang.org)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

## Overview

**Artifacts Manager Core** is the foundational library for the Artifacts Manager system - a blockchain-based document management platform. This library provides shared data models, repository interfaces, blockchain logic, and edition management that powers both the Community Edition (CE) and Enterprise Edition (EE).

## Purpose

This core library enables:

- **Code Reuse**: Shared data models and interfaces between CE and EE editions
- **Database Abstraction**: Repository pattern allowing different database backends (BadgerDB for CE, GORM for EE)
- **Blockchain Logic**: Immutable version control with SHA-256 checksums
- **Edition Management**: Feature flag system for CE vs EE differentiation
- **Type Safety**: Consistent data structures across the entire ecosystem

## Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                 Artifacts Manager Core                       │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐   │
│  │  Models  │  │Repository│  │Blockchain│  │ Edition  │   │
│  │          │  │Interfaces│  │  Logic   │  │  Flags   │   │
│  └──────────┘  └──────────┘  └──────────┘  └──────────┘   │
└─────────────────────────────────────────────────────────────┘
         ▲                                        ▲
         │                                        │
    ┌────┴────┐                            ┌─────┴──────┐
    │   CE    │                            │     EE     │
    │(BadgerDB)│                            │   (GORM)   │
    └─────────┘                            └────────────┘
```

## Package Structure

### `/models`

Core data models for the entire system:

- **User**: User accounts, profiles, authentication
- **Artifact**: Digital documents/files with metadata
- **Blockchain**: Block and chain structures for version control
- **Permission**: Access control and sharing
- **Amendment**: Collaborative change proposals
- **Group**: Team-based sharing
- **Comment**: Feedback and discussions
- **Reaction**: Likes and dislikes
- **ShareableLink**: Temporary access links

### `/repositories`

Repository interfaces defining data access patterns:

- `UserRepository`: User CRUD operations
- `ArtifactRepository`: Artifact management and search
- `BlockchainRepository`: Blockchain storage and retrieval
- `PermissionRepository`: Access control management
- `AmendmentRepository`: Change proposal workflow
- `GroupRepository`: Group management
- `CommentRepository`: Comment operations
- `ReactionRepository`: Reaction tracking
- `ShareableLinkRepository`: Link generation and validation

### `/blockchain`

Blockchain implementation logic:

- **Block Creation**: Genesis and version blocks
- **Chain Management**: Block linking and validation
- **Verification**: Chain integrity checks
- **Hashing**: SHA-256 checksums for tamper detection

### `/edition`

Edition and feature management:

- **Edition Types**: Community vs Enterprise
- **Feature Flags**: Runtime feature detection
- **Features Interface**: Edition-specific capabilities

## Installation

### For CE/EE Projects

Add as a dependency in your `go.mod`:

```bash
go get github.com/madhu72/artifactsmanager-core@v1.0.0
```

Or manually:

```go
require github.com/madhu72/artifactsmanager-core v1.0.0
```

## Usage

### Importing Models

```go
import "github.com/madhu72/artifactsmanager-core/models"

func CreateUser() {
    user := &models.User{
        ID:       "user123",
        Username: "johndoe",
        Email:    "john@example.com",
        Profile: models.UserProfile{
            FullName: "John Doe",
            Bio:      "Software Engineer",
        },
    }
}
```

### Implementing Repository Interfaces

#### BadgerDB Implementation (CE)

```go
import (
    "github.com/madhu72/artifactsmanager-core/models"
    "github.com/madhu72/artifactsmanager-core/repositories"
)

type BadgerUserRepository struct {
    db *badger.DB
}

// Implement UserRepository interface
func (r *BadgerUserRepository) Create(user *models.User) error {
    // BadgerDB-specific implementation
}

func (r *BadgerUserRepository) GetByID(id string) (*models.User, error) {
    // BadgerDB-specific implementation
}

// ... implement all interface methods
```

#### GORM Implementation (EE)

```go
import (
    "github.com/madhu72/artifactsmanager-core/models"
    "github.com/madhu72/artifactsmanager-core/repositories"
    "gorm.io/gorm"
)

type GormUserRepository struct {
    db *gorm.DB
}

// Implement UserRepository interface
func (r *GormUserRepository) Create(user *models.User) error {
    return r.db.Create(user).Error
}

func (r *GormUserRepository) GetByID(id string) (*models.User, error) {
    var user models.User
    err := r.db.Where("id = ?", id).First(&user).Error
    return &user, err
}

// ... implement all interface methods
```

### Using Blockchain Logic

```go
import (
    "github.com/madhu72/artifactsmanager-core/blockchain"
    "github.com/madhu72/artifactsmanager-core/models"
)

// Create genesis block for new artifact
func CreateArtifactChain(artifactID string, creatorID string, documentHash string) *models.Block {
    return blockchain.NewGenesisBlock(artifactID, creatorID, documentHash)
}

// Add version block
func AddVersion(chain *models.Blockchain, actorID string, newHash string) *models.Block {
    previousBlock := chain.Blocks[len(chain.Blocks)-1]
    newBlock := blockchain.NewBlock(
        previousBlock.Index+1,
        chain.ArtifactID,
        previousBlock.Hash,
        newHash,
        actorID,
        "UPDATE",
    )
    return newBlock
}

// Verify chain integrity
func VerifyChain(chain *models.Blockchain) bool {
    return blockchain.VerifyChain(chain)
}
```

### Edition Detection

```go
import "github.com/madhu72/artifactsmanager-core/edition"

type CEFeatures struct{}

func (f *CEFeatures) IsEnabled(flag edition.FeatureFlag) bool {
    // CE only supports basic features
    switch flag {
    case edition.FeatureAnalytics, edition.FeatureRBAC, edition.FeatureSSO:
        return false // EE only
    default:
        return true
    }
}

func (f *CEFeatures) GetEdition() edition.Edition {
    return edition.Community
}

func (f *CEFeatures) GetFeatures() []edition.FeatureFlag {
    return []edition.FeatureFlag{} // Basic features only
}
```

## Repository Interface Details

All repository interfaces follow consistent patterns:

### Standard CRUD Methods

```go
Create(entity *models.Entity) error
GetByID(id string) (*models.Entity, error)
Update(entity *models.Entity) error
Delete(id string) error
List(limit, offset int) ([]*models.Entity, error)
```

### Specialized Methods

- **ArtifactRepository**: `Search()`, `GetByCreator()`, `GetByChainID()`
- **BlockchainRepository**: `SaveBlock()`, `GetChain()`, `GetLatestBlock()`
- **PermissionRepository**: `GetByArtifact()`, `GetByUser()`, `HasPermission()`
- **AmendmentRepository**: `GetPending()`, `Approve()`, `Reject()`
- **GroupRepository**: `AddMember()`, `RemoveMember()`, `GetMembers()`

## Blockchain Features

### Block Structure

Each block contains:

- **Index**: Sequential block number
- **Timestamp**: Creation time
- **PreviousHash**: Link to previous block
- **Hash**: Current block hash (SHA-256)
- **ArtifactID**: Document identifier
- **DocumentHash**: File checksum
- **Version**: Version number
- **Action**: CREATE, UPDATE, SHARE, COMMENT
- **CreatorID**: Original creator
- **ActorID**: User who performed action
- **Signature**: Digital signature
- **Metadata**: Additional data

### Chain Validation

- Genesis block validation
- Hash chain verification
- Timestamp ordering
- Document hash integrity
- Signature verification

## Edition Feature Flags

Available feature flags for CE vs EE differentiation:

- `FeatureAnalytics`: Usage analytics and insights (EE only)
- `FeatureRBAC`: Role-based access control (EE only)
- `FeatureAudit`: Comprehensive audit logging (EE only)
- `FeatureMultiTenant`: Multi-tenancy support (EE only)
- `FeatureExternalStore`: S3/cloud storage (EE only)
- `FeatureAdvancedSearch`: Full-text search (EE only)
- `FeatureSSO`: Single sign-on integration (EE only)
- `FeatureLDAP`: LDAP/Active Directory (EE only)
- `FeatureMFA`: Multi-factor authentication (EE only)
- `FeatureBackupRestore`: Automated backup/restore (EE only)

## Development

### Building

```bash
go build ./...
```

### Testing

```bash
go test ./...
```

### Adding New Models

1. Create model in `/models`
2. Define repository interface in `/repositories`
3. Implement in CE (BadgerDB) and EE (GORM)
4. Update documentation

## Versioning

This library follows [Semantic Versioning](https://semver.org/):

- **MAJOR**: Incompatible API changes
- **MINOR**: New functionality (backwards-compatible)
- **PATCH**: Bug fixes (backwards-compatible)

Current version: **v1.0.0**

## Dependencies

### Required

- Go 1.25.1 or higher

### No External Dependencies

This core library has **zero external dependencies** to remain lightweight and portable. All code is standard Go library only.

### Implementation Dependencies

CE and EE implementations will add:

- **CE**: `github.com/dgraph-io/badger/v3`
- **EE**: `gorm.io/gorm`, `gorm.io/driver/postgres`, etc.

## Projects Using This Library

- **Artifacts Manager CE**: Open-source, BadgerDB-based, MIT licensed
  - Repository: `github.com/madhu72/artifactsmanager-ce`
  - License: MIT
  - Database: BadgerDB (embedded)

- **Artifacts Manager EE**: Commercial, GORM-based, advanced features
  - Repository: `github.com/madhu72/artifactsmanager-ee`
  - License: Commercial
  - Database: PostgreSQL, MySQL, SQLite (via GORM)

## Contributing

This is a shared core library. Changes must be:

1. Backwards-compatible (unless major version bump)
2. Database-agnostic (work with both BadgerDB and GORM)
3. Edition-neutral (CE and EE compatible)
4. Well-documented
5. Tested

## License

MIT License - see [LICENSE](LICENSE) file for details.

## Support

- **Issues**: [GitHub Issues](https://github.com/madhu72/artifactsmanager-core/issues)
- **Documentation**: [Full Documentation](https://docs.artifactsmanager.dev)
- **Community**: [Discussions](https://github.com/madhu72/artifactsmanager-core/discussions)

## Roadmap

### v1.1.0 (Planned)
- Enhanced blockchain validation
- Additional repository methods
- Performance optimizations

### v2.0.0 (Future)
- Plugin system for custom storage backends
- Advanced cryptography features
- Distributed blockchain support

---

**Built with Go** | **Powering Artifacts Manager CE and EE**
