package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	// Application metadata
	ServiceName string `mapstructure:"SERVICE_NAME"`
	Environment string `mapstructure:"ENVIRONMENT"`

	// Server configuration
	Port int `mapstructure:"PORT"`
}

// Validate checks if all required fields are set.
func (c Config) Validate() error {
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

// ParsePort parses a port string and returns an integer.
func ParsePort(portStr string) int {
	portStr = strings.TrimPrefix(portStr, ":")
	port, err := strconv.Atoi(portStr)

	if err != nil || port < 0 {
		return 8080
	}

	return port
}

// Identify the environment based on the GO_ENV variable
func Identify() string {
	env := os.Getenv("GO_ENV")
	if env == "" {
		env = "local"
	}
	return env
}
