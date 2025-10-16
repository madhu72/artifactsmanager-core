package edition

// Edition represents the product edition type
type Edition string

const (
	// Community edition (open-source, BadgerDB)
	Community Edition = "ce"
	// Enterprise edition (commercial, GORM with PostgreSQL/MySQL/SQLite)
	Enterprise Edition = "ee"
)

// FeatureFlag represents a feature that may be edition-specific
type FeatureFlag string

const (
	// FeatureAnalytics enables usage analytics and reporting
	FeatureAnalytics FeatureFlag = "analytics"

	// FeatureRBAC enables role-based access control
	FeatureRBAC FeatureFlag = "rbac"

	// FeatureAudit enables comprehensive audit logging
	FeatureAudit FeatureFlag = "audit"

	// FeatureMultiTenant enables multi-tenancy support
	FeatureMultiTenant FeatureFlag = "multi_tenant"

	// FeatureExternalStore enables external storage (S3, Azure, GCS)
	FeatureExternalStore FeatureFlag = "external_storage"

	// FeatureAdvancedSearch enables advanced search capabilities
	FeatureAdvancedSearch FeatureFlag = "advanced_search"

	// FeatureSSO enables single sign-on integration
	FeatureSSO FeatureFlag = "sso"

	// FeatureLDAP enables LDAP/Active Directory integration
	FeatureLDAP FeatureFlag = "ldap"

	// FeatureMFA enables multi-factor authentication
	FeatureMFA FeatureFlag = "mfa"

	// FeatureBackupRestore enables automated backup and restore
	FeatureBackupRestore FeatureFlag = "backup_restore"
)

// Features defines the interface for edition-specific feature detection
type Features interface {
	// IsEnabled checks if a specific feature is enabled in this edition
	IsEnabled(flag FeatureFlag) bool

	// GetEdition returns the current edition type
	GetEdition() Edition

	// GetFeatures returns all enabled features for this edition
	GetFeatures() []FeatureFlag
}
