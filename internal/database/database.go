package database

import (
	"fmt"
	"time"

	"github.com/JimmyRamsamynaick/KubeGuard/internal/config"
	"github.com/JimmyRamsamynaick/KubeGuard/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Connect establishes a connection to the PostgreSQL database
func Connect(cfg config.DatabaseConfig) (*gorm.DB, error) {
	dsn := cfg.GetDatabaseDSN()

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
		NowFunc: func() time.Time {
			return time.Now().UTC()
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Configure connection pool
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	// Set connection pool settings
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	// Test connection
	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return db, nil
}

// Migrate runs database migrations
func Migrate(db *gorm.DB) error {
	// Auto-migrate all models
	err := db.AutoMigrate(
		&models.Cluster{},
		&models.Namespace{},
		&models.Pod{},
		&models.Container{},
		&models.SecurityScan{},
		&models.Vulnerability{},
		&models.PolicyViolation{},
		&models.Alert{},
		&models.AuditLog{},
		&models.Metric{},
	)
	if err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	// Create indexes for better performance
	if err := createIndexes(db); err != nil {
		return fmt.Errorf("failed to create indexes: %w", err)
	}

	return nil
}

func createIndexes(db *gorm.DB) error {
	// Security scan indexes
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_security_scans_cluster_id ON security_scans(cluster_id)").Error; err != nil {
		return err
	}
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_security_scans_namespace ON security_scans(namespace)").Error; err != nil {
		return err
	}
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_security_scans_created_at ON security_scans(created_at)").Error; err != nil {
		return err
	}

	// Vulnerability indexes
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_vulnerabilities_severity ON vulnerabilities(severity)").Error; err != nil {
		return err
	}
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_vulnerabilities_scan_id ON vulnerabilities(security_scan_id)").Error; err != nil {
		return err
	}

	// Policy violation indexes
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_policy_violations_severity ON policy_violations(severity)").Error; err != nil {
		return err
	}
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_policy_violations_resource ON policy_violations(resource_type, resource_name)").Error; err != nil {
		return err
	}

	// Alert indexes
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_alerts_status ON alerts(status)").Error; err != nil {
		return err
	}
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_alerts_severity ON alerts(severity)").Error; err != nil {
		return err
	}
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_alerts_created_at ON alerts(created_at)").Error; err != nil {
		return err
	}

	// Audit log indexes
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_audit_logs_action ON audit_logs(action)").Error; err != nil {
		return err
	}
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_audit_logs_user ON audit_logs(user_id)").Error; err != nil {
		return err
	}
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_audit_logs_timestamp ON audit_logs(timestamp)").Error; err != nil {
		return err
	}

	// Metric indexes
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_metrics_name ON metrics(name)").Error; err != nil {
		return err
	}
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_metrics_timestamp ON metrics(timestamp)").Error; err != nil {
		return err
	}
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_metrics_resource ON metrics(resource_type, resource_name)").Error; err != nil {
		return err
	}

	return nil
}