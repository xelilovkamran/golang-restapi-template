package config

import (
	"fmt"
	"strings"
)

type Config struct {
	// Application metadata
	ServiceName string `mapstructure:"SERVICE_NAME"`
	Environment string `mapstructure:"ENVIRONMENT"`

	// Server configuration
	Port int `mapstructure:"PORT"`

	// Database configuration
	DBHost     string `mapstructure:"DB_HOST"`
	DBPort     string `mapstructure:"DB_PORT"`
	DBUser     string `mapstructure:"DB_USER"`
	DBPassword string `mapstructure:"DB_PASSWORD"`
	DBName     string `mapstructure:"DB_NAME"`
}

// DSN returns the database connection string.
func (c *Config) DSN() string {
	return fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		c.DBHost, c.DBPort, c.DBUser, c.DBPassword, c.DBName)
}

// Validate checks if all required fields are set.
func (c *Config) Validate() error {
	var missingFields []string

	if c.ServiceName == "" {
		missingFields = append(missingFields, "SERVICE_NAME")
	}
	if c.Port == 0 {
		missingFields = append(missingFields, "PORT")
	}

	if len(missingFields) > 0 {
		return fmt.Errorf("missing required fields: %s", strings.Join(missingFields, ", "))
	}

	return nil
}
