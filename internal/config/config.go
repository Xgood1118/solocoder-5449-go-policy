package config

import (
	"os"
	"path/filepath"
	"strconv"
)

type Config struct {
	DBKey       string
	DBPath      string
	ArchiveDir  string
	HTTPPort    int
	JSONDataDir string
	LogDir      string
}

var AppConfig *Config

func Load() *Config {
	cfg := &Config{
		DBKey:       getEnv("POLICY_DB_KEY", "default-dev-key-change-in-production-32bytes!"),
		DBPath:      getEnv("POLICY_DB_PATH", filepath.Join(".", "data", "policy.db")),
		ArchiveDir:  getEnv("POLICY_ARCHIVE_DIR", filepath.Join(".", "archive")),
		HTTPPort:    getEnvInt("POLICY_HTTP_PORT", 9090),
		JSONDataDir: getEnv("POLICY_JSON_DIR", filepath.Join(".", "data", "json")),
		LogDir:      getEnv("POLICY_LOG_DIR", filepath.Join(".", "logs")),
	}
	AppConfig = cfg
	return cfg
}

func getEnv(key, defaultValue string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return defaultValue
}
