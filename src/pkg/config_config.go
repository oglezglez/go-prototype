package config

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/viper"
)

func GetConfig() viper.Viper {
	viperCfg := viper.New()

	viperCfg.SetDefault("app.name", "go-prototype")
	viperCfg.SetDefault("inbound.adapter", "http")
	viperCfg.SetDefault("outbound.adapter", "mock")
	viperCfg.SetDefault("outbound.postgres.host", "127.0.0.1")
	viperCfg.SetDefault("outbound.postgres.port", 5432)
	viperCfg.SetDefault("outbound.postgres.user", "postgres")
	viperCfg.SetDefault("outbound.postgres.password", "postgres")
	viperCfg.SetDefault("outbound.postgres.database", "go_prototype")
	viperCfg.SetDefault("outbound.postgres.sslmode", "disable")
	viperCfg.SetDefault("outbound.postgres.max_open_conns", 5)
	viperCfg.SetDefault("outbound.postgres.max_idle_conns", 5)
	viperCfg.SetDefault("outbound.postgres.conn_max_lifetime", 30*time.Minute)
	viperCfg.SetDefault("outbound.mongodb.uri", "mongodb://127.0.0.1:27017")
	viperCfg.SetDefault("outbound.mongodb.database", "go_prototype")
	viperCfg.SetDefault("outbound.mongodb.collection", "repository_items")
	viperCfg.SetDefault("outbound.mongodb.connect_timeout", 5*time.Second)
	viperCfg.SetDefault("greeting.message", "Hello")
	viperCfg.SetDefault("greeting.default_name", "World")
	viperCfg.SetDefault("http.host", "0.0.0.0")
	viperCfg.SetDefault("http.port", 8080)
	viperCfg.SetDefault("http.read_timeout", 5*time.Second)
	viperCfg.SetDefault("http.write_timeout", 5*time.Second)
	viperCfg.SetDefault("http.idle_timeout", 30*time.Second)
	viperCfg.SetDefault("http.shutdown_timeout", 10*time.Second)
	viperCfg.SetDefault("http.oauth2.enabled", false)
	viperCfg.SetDefault("http.oauth2.introspection_url", "")
	viperCfg.SetDefault("http.oauth2.client_id", "")
	viperCfg.SetDefault("http.oauth2.client_secret", "")
	viperCfg.SetDefault("http.oauth2.required_scopes", []string{})
	viperCfg.SetDefault("grpc.host", "0.0.0.0")
	viperCfg.SetDefault("grpc.port", 9090)
	viperCfg.SetDefault("grpc.shutdown_timeout", 10*time.Second)
	viperCfg.SetDefault("logging.level", "info")
	viperCfg.SetDefault("logging.format", "json")
	viperCfg.SetDefault("logging.add_source", false)

	viperCfg.SetConfigName("config")
	viperCfg.SetConfigType("yaml")
	viperCfg.AddConfigPath("./conf")
	viperCfg.AddConfigPath("/conf")

	viperCfg.SetEnvPrefix("APP")
	viperCfg.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viperCfg.AutomaticEnv()

	if err := viperCfg.ReadInConfig(); err != nil {
		var configFileNotFoundError viper.ConfigFileNotFoundError
		if !errors.As(err, &configFileNotFoundError) {
			_, _ = fmt.Fprintf(os.Stderr, "warning: unable to read config: %v\n", err)
		}
	}

	return *viperCfg
}
