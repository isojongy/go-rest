package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	AppName     string         `mapstructure:"APP_NAME"`
	AppEnv      string         `mapstructure:"APP_ENV"`
	Host        string         `mapstructure:"APP_HOST"`
	Port        int            `mapstructure:"APP_PORT"`
	UploadDir   string         `mapstructure:"APP_UPLOAD_DIR"`
	MaxUploadMB int64          `mapstructure:"APP_MAX_UPLOAD_MB"`
	Postgres    PostgresConfig `mapstructure:",squash"`
	Mongo       MongoConfig    `mapstructure:",squash"`
}

type PostgresConfig struct {
	DSN                    string `mapstructure:"POSTGRES_DSN"`
	MaxOpenConns           int    `mapstructure:"POSTGRES_MAX_OPEN_CONNS"`
	MaxIdleConns           int    `mapstructure:"POSTGRES_MAX_IDLE_CONNS"`
	ConnMaxLifetimeMinutes int    `mapstructure:"POSTGRES_CONN_MAX_LIFETIME_MINUTES"`
	ConnMaxIdleTimeMinutes int    `mapstructure:"POSTGRES_CONN_MAX_IDLE_TIME_MINUTES"`
	PingTimeoutSeconds     int    `mapstructure:"POSTGRES_PING_TIMEOUT_SECONDS"`
}

type MongoConfig struct {
	URI                   string `mapstructure:"MONGO_URI"`
	Database              string `mapstructure:"MONGO_DATABASE"`
	AuditCollection       string `mapstructure:"MONGO_AUDIT_COLLECTION"`
	AuditTTLHours         int    `mapstructure:"MONGO_AUDIT_TTL_HOURS"`
	ConnectTimeoutSeconds int    `mapstructure:"MONGO_CONNECT_TIMEOUT_SECONDS"`
	PingTimeoutSeconds    int    `mapstructure:"MONGO_PING_TIMEOUT_SECONDS"`
}

func Load() (Config, error) {
	v := viper.New()
	v.SetConfigName(".env")
	v.SetConfigType("env")
	v.AddConfigPath(".")
	v.AddConfigPath("./cmd/api")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	setDefaults(v)

	_ = v.ReadInConfig()

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return Config{}, fmt.Errorf("unmarshal config: %w", err)
	}

	return cfg, nil
}

func setDefaults(v *viper.Viper) {
	v.SetDefault("APP_NAME", "go-rest")
	v.SetDefault("APP_ENV", "development")
	v.SetDefault("APP_HOST", "0.0.0.0")
	v.SetDefault("APP_PORT", 8080)
	v.SetDefault("APP_UPLOAD_DIR", "uploads")
	v.SetDefault("APP_MAX_UPLOAD_MB", 8)

	v.SetDefault("POSTGRES_DSN", "postgres://postgres:postgres@localhost:5432/go_rest?sslmode=disable")
	v.SetDefault("POSTGRES_MAX_OPEN_CONNS", 25)
	v.SetDefault("POSTGRES_MAX_IDLE_CONNS", 5)
	v.SetDefault("POSTGRES_CONN_MAX_LIFETIME_MINUTES", 30)
	v.SetDefault("POSTGRES_CONN_MAX_IDLE_TIME_MINUTES", 15)
	v.SetDefault("POSTGRES_PING_TIMEOUT_SECONDS", 3)

	v.SetDefault("MONGO_URI", "mongodb://localhost:27017")
	v.SetDefault("MONGO_DATABASE", "go_rest")
	v.SetDefault("MONGO_AUDIT_COLLECTION", "audit_logs")
	v.SetDefault("MONGO_AUDIT_TTL_HOURS", 168)
	v.SetDefault("MONGO_CONNECT_TIMEOUT_SECONDS", 5)
	v.SetDefault("MONGO_PING_TIMEOUT_SECONDS", 3)
}
