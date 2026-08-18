package config

import (
	"os"
	"strconv"
	"strings"
)

// Identify the environment based on the GO_ENV variable
func Identify() string {
	env := os.Getenv("APP_ENV")
	if env == "" {
		env = "local"
	}
	return env
}

// ParsePort parses a port string and returns an integer.
func ParsePort(port string) int {
	port = strings.TrimPrefix(port, ":")
	p, err := strconv.Atoi(port)
	if err != nil {
		return 8080
	}
	return p
}
