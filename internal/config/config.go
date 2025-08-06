// Package config handles loading and managing application configurations.
package config

import (
	"time"

	"github.com/spf13/viper"
)

// Config holds all configurable parameters for the service.
type Config struct {
	APIEndpoint  string        `mapstructure:"api_endpoint"`   // Endpoint for log API
	S3Bucket     string        `mapstructure:"s3_bucket"`      // S3 bucket name
	Interval     time.Duration `mapstructure:"interval"`       // Ingestion interval (e.g., 5m)
	AWSRegion    string        `mapstructure:"aws_region"`     // AWS region
	AWSAccessKey string        `mapstructure:"aws_access_key"` // AWS access key
	AWSSecretKey string        `mapstructure:"aws_secret_key"` // AWS secret key
	ServerPort   string        `mapstructure:"server_port"`    // HTTP server port
}

// LoadConfig reads configuration from file or environment variables.
// It falls back to defaults if not provided.
func LoadConfig() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AutomaticEnv() // Override with env vars

	// Defaults
	viper.SetDefault("interval", 5*time.Minute)
	viper.SetDefault("server_port", ":8080")

	if err := viper.ReadInConfig(); err != nil {
		// Ignore if config file not found; use env vars
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
