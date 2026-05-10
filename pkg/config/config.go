package config

import (
	"os"
	"strconv"
)

type Config struct {
	HTTPPort              string
	FirecrackerBinaryPath string
	FirecrackerWorkspace  string
	BridgeName            string
	GuestSubnetPrefix     string
}

func Load() Config {
	port := getEnv("HTTP_PORT", "8080")
	return Config{
		HTTPPort:              normalizePort(port),
		FirecrackerBinaryPath: getEnv("FIRECRACKER_BIN", "/usr/local/bin/firecracker"),
		FirecrackerWorkspace:  getEnv("FIRECRACKER_WORKSPACE", "/tmp/microvm"),
		BridgeName:            getEnv("MICROVM_BRIDGE", "fcbr0"),
		GuestSubnetPrefix:     getEnv("MICROVM_SUBNET_PREFIX", "172.16.0"),
	}
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func normalizePort(port string) string {
	if _, err := strconv.Atoi(port); err == nil {
		return ":" + port
	}
	if len(port) > 0 && port[0] == ':' {
		return port
	}
	return ":8080"
}
