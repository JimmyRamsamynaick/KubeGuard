package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

// Config represents the application configuration
type Config struct {
	Server     ServerConfig     `mapstructure:"server"`
	Database   DatabaseConfig   `mapstructure:"database"`
	Kubernetes KubernetesConfig `mapstructure:"kubernetes"`
	Scanner    ScannerConfig    `mapstructure:"scanner"`
	LogLevel   string           `mapstructure:"log_level"`
}

// ServerConfig represents HTTP server configuration
type ServerConfig struct {
	Port int    `mapstructure:"port"`
	Host string `mapstructure:"host"`
}

// DatabaseConfig represents database configuration
type DatabaseConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	Database string `mapstructure:"database"`
	SSLMode  string `mapstructure:"ssl_mode"`
}

// KubernetesConfig represents Kubernetes client configuration
type KubernetesConfig struct {
	ConfigPath string `mapstructure:"config_path"`
	InCluster  bool   `mapstructure:"in_cluster"`
}

// ScannerConfig represents security scanner configuration
type ScannerConfig struct {
	Interval         int      `mapstructure:"interval"`
	EnabledChecks    []string `mapstructure:"enabled_checks"`
	CriticalSeverity bool     `mapstructure:"critical_severity"`
	HighSeverity     bool     `mapstructure:"high_severity"`
	MediumSeverity   bool     `mapstructure:"medium_severity"`
	LowSeverity      bool     `mapstructure:"low_severity"`
}

// Load loads configuration from environment variables and config files
func Load() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./configs")
	viper.AddConfigPath("/etc/kubeguard")

	// Set defaults
	setDefaults()

	// Read config file if it exists
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("error reading config file: %w", err)
		}
	}

	// Override with environment variables
	viper.AutomaticEnv()

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("error unmarshaling config: %w", err)
	}

	// Validate configuration
	if err := validateConfig(&config); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return &config, nil
}

func setDefaults() {
	// Server defaults
	viper.SetDefault("server.port", 8080)
	viper.SetDefault("server.host", "0.0.0.0")

	// Database defaults
	viper.SetDefault("database.host", "localhost")
	viper.SetDefault("database.port", 5432)
	viper.SetDefault("database.user", "kubeguard")
	viper.SetDefault("database.password", "kubeguard")
	viper.SetDefault("database.database", "kubeguard")
	viper.SetDefault("database.ssl_mode", "disable")

	// Kubernetes defaults
	homeDir, _ := os.UserHomeDir()
	defaultKubeConfig := filepath.Join(homeDir, ".kube", "config")
	viper.SetDefault("kubernetes.config_path", defaultKubeConfig)
	viper.SetDefault("kubernetes.in_cluster", false)

	// Scanner defaults
	viper.SetDefault("scanner.interval", 300) // 5 minutes
	viper.SetDefault("scanner.enabled_checks", []string{
		"privileged_containers",
		"root_user",
		"capabilities",
		"host_network",
		"host_pid",
		"host_ipc",
		"security_context",
		"resource_limits",
		"image_vulnerabilities",
		"network_policies",
	})
	viper.SetDefault("scanner.critical_severity", true)
	viper.SetDefault("scanner.high_severity", true)
	viper.SetDefault("scanner.medium_severity", true)
	viper.SetDefault("scanner.low_severity", false)

	// Logging defaults
	viper.SetDefault("log_level", "info")
}

func validateConfig(config *Config) error {
	// Validate server configuration
	if config.Server.Port <= 0 || config.Server.Port > 65535 {
		return fmt.Errorf("invalid server port: %d", config.Server.Port)
	}

	// Validate database configuration
	if config.Database.Host == "" {
		return fmt.Errorf("database host is required")
	}
	if config.Database.Port <= 0 || config.Database.Port > 65535 {
		return fmt.Errorf("invalid database port: %d", config.Database.Port)
	}
	if config.Database.User == "" {
		return fmt.Errorf("database user is required")
	}
	if config.Database.Database == "" {
		return fmt.Errorf("database name is required")
	}

	// Validate Kubernetes configuration
	if !config.Kubernetes.InCluster && config.Kubernetes.ConfigPath == "" {
		return fmt.Errorf("kubernetes config path is required when not running in cluster")
	}

	// Validate scanner configuration
	if config.Scanner.Interval < 60 {
		return fmt.Errorf("scanner interval must be at least 60 seconds")
	}

	// Validate log level
	validLogLevels := []string{"debug", "info", "warn", "error"}
	validLevel := false
	for _, level := range validLogLevels {
		if config.LogLevel == level {
			validLevel = true
			break
		}
	}
	if !validLevel {
		return fmt.Errorf("invalid log level: %s", config.LogLevel)
	}

	return nil
}

// GetDatabaseDSN returns the database connection string
func (c *DatabaseConfig) GetDatabaseDSN() string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.Host, c.Port, c.User, c.Password, c.Database, c.SSLMode)
}