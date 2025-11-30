package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type DBConfig struct {
	Name               string `yaml:"name"`
	DSN                string `yaml:"dsn"`

	Host               string `yaml:"host"`
	Port               int    `yaml:"port"`
	Username           string `yaml:"username"`
	Password           string `yaml:"password"`
	Database           string `yaml:"database"`
	SSL                bool   `yaml:"ssl"`
	RejectUnauthorized bool   `yaml:"rejectUnauthorized"`
}

type Config struct {
	Env       string     `yaml:"env"`
	Databases []DBConfig `yaml:"databases"`
}

// LoadConfig reads YAML from disk.
func LoadConfig(path string) (*Config, error) {
	b, err := os.ReadFile(path)
	if err != nil { return nil, err }
	var cfg Config
	if err := yaml.Unmarshal(b, &cfg); err != nil { return nil, err }
	return &cfg, nil
}

// BuildDSN returns the explicit DSN if provided,
// or constructs one from host/port/user/password/db + ssl flags.
func (db DBConfig) BuildDSN() string {
	if db.DSN != "" { return db.DSN }

	sslMode := "disable"
	if db.SSL {
		// if SSL required but certificate verification is disabled, you may want "require" or "allow"
		if db.RejectUnauthorized {
			sslMode = "require"
		} else {
			sslMode = "disable"
		}
	}
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=%s",
		db.Username, db.Password, db.Host, db.Port, db.Database, sslMode,
	)
}
