package config

import (
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/viper"
)

type HTTPConfig struct {
	Host            string
	Port            int
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	IdleTimeout     time.Duration
	ShutdownTimeout time.Duration
}

type OAuth2Config struct {
	Enabled          bool
	IntrospectionURL string
	ClientID         string
	ClientSecret     string
	RequiredScopes   []string
}

func (cfg HTTPConfig) Address() string {
	return net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port))
}

type GreetingConfig struct {
	AppName     string
	Message     string
	DefaultName string
}

type InboundConfig struct {
	Adapters []string
}

type OutboundConfig struct {
	Adapter string
}

type GRPCConfig struct {
	Host            string
	Port            int
	ShutdownTimeout time.Duration
}

type PostgresConfig struct {
	Host            string
	Port            int
	User            string
	Password        string
	Database        string
	SSLMode         string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

type MongoConfig struct {
	URI            string
	Database       string
	Collection     string
	ConnectTimeout time.Duration
}

func (cfg GRPCConfig) Address() string {
	return net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port))
}

func (cfg PostgresConfig) ConnectionString() string {
	query := url.Values{}
	query.Set("sslmode", cfg.SSLMode)

	connectionURL := &url.URL{
		Scheme:   "postgres",
		Host:     net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port)),
		Path:     "/" + cfg.Database,
		RawQuery: query.Encode(),
	}

	if cfg.Password == "" {
		connectionURL.User = url.User(cfg.User)
	} else {
		connectionURL.User = url.UserPassword(cfg.User, cfg.Password)
	}

	return connectionURL.String()
}

func GetHTTPConfig(viperCfg viper.Viper) HTTPConfig {
	return HTTPConfig{
		Host:            viperCfg.GetString("http.host"),
		Port:            viperCfg.GetInt("http.port"),
		ReadTimeout:     viperCfg.GetDuration("http.read_timeout"),
		WriteTimeout:    viperCfg.GetDuration("http.write_timeout"),
		IdleTimeout:     viperCfg.GetDuration("http.idle_timeout"),
		ShutdownTimeout: viperCfg.GetDuration("http.shutdown_timeout"),
	}
}

func GetOAuth2Config(viperCfg viper.Viper) OAuth2Config {
	return OAuth2Config{
		Enabled:          viperCfg.GetBool("http.oauth2.enabled"),
		IntrospectionURL: viperCfg.GetString("http.oauth2.introspection_url"),
		ClientID:         viperCfg.GetString("http.oauth2.client_id"),
		ClientSecret:     viperCfg.GetString("http.oauth2.client_secret"),
		RequiredScopes:   viperCfg.GetStringSlice("http.oauth2.required_scopes"),
	}
}

func GetGreetingConfig(viperCfg viper.Viper) GreetingConfig {
	return GreetingConfig{
		AppName:     viperCfg.GetString("app.name"),
		Message:     viperCfg.GetString("greeting.message"),
		DefaultName: viperCfg.GetString("greeting.default_name"),
	}
}

func GetInboundConfig(viperCfg viper.Viper) InboundConfig {
	adapters := normalizeAdapters(viperCfg.GetStringSlice("inbound.adapters"))
	if len(adapters) == 0 {
		legacyAdapter := strings.TrimSpace(viperCfg.GetString("inbound.adapter"))
		adapters = normalizeAdapters(strings.Split(legacyAdapter, ","))
	}

	if len(adapters) == 0 {
		adapters = []string{"http"}
	}

	return InboundConfig{Adapters: adapters}
}

func GetOutboundConfig(viperCfg viper.Viper) OutboundConfig {
	adapter := strings.ToLower(strings.TrimSpace(viperCfg.GetString("outbound.adapter")))
	if adapter == "" {
		adapter = "mock"
	}

	return OutboundConfig{Adapter: adapter}
}

func GetGRPCConfig(viperCfg viper.Viper) GRPCConfig {
	return GRPCConfig{
		Host:            viperCfg.GetString("grpc.host"),
		Port:            viperCfg.GetInt("grpc.port"),
		ShutdownTimeout: viperCfg.GetDuration("grpc.shutdown_timeout"),
	}
}

func GetPostgresConfig(viperCfg viper.Viper) PostgresConfig {
	return PostgresConfig{
		Host:            viperCfg.GetString("outbound.postgres.host"),
		Port:            viperCfg.GetInt("outbound.postgres.port"),
		User:            viperCfg.GetString("outbound.postgres.user"),
		Password:        viperCfg.GetString("outbound.postgres.password"),
		Database:        viperCfg.GetString("outbound.postgres.database"),
		SSLMode:         viperCfg.GetString("outbound.postgres.sslmode"),
		MaxOpenConns:    viperCfg.GetInt("outbound.postgres.max_open_conns"),
		MaxIdleConns:    viperCfg.GetInt("outbound.postgres.max_idle_conns"),
		ConnMaxLifetime: viperCfg.GetDuration("outbound.postgres.conn_max_lifetime"),
	}
}

func GetMongoConfig(viperCfg viper.Viper) MongoConfig {
	return MongoConfig{
		URI:            viperCfg.GetString("outbound.mongodb.uri"),
		Database:       viperCfg.GetString("outbound.mongodb.database"),
		Collection:     viperCfg.GetString("outbound.mongodb.collection"),
		ConnectTimeout: viperCfg.GetDuration("outbound.mongodb.connect_timeout"),
	}
}

func normalizeAdapters(rawAdapters []string) []string {
	normalizedAdapters := make([]string, 0, len(rawAdapters))
	knownAdapters := make(map[string]struct{})

	for _, rawAdapter := range rawAdapters {
		for _, rawToken := range strings.Split(rawAdapter, ",") {
			adapter := strings.ToLower(strings.TrimSpace(rawToken))
			switch adapter {
			case "", "none":
				continue
			case "both", "all":
				for _, expandedAdapter := range []string{"http", "grpc"} {
					if _, exists := knownAdapters[expandedAdapter]; exists {
						continue
					}
					knownAdapters[expandedAdapter] = struct{}{}
					normalizedAdapters = append(normalizedAdapters, expandedAdapter)
				}
			default:
				if _, exists := knownAdapters[adapter]; exists {
					continue
				}
				knownAdapters[adapter] = struct{}{}
				normalizedAdapters = append(normalizedAdapters, adapter)
			}
		}
	}

	return normalizedAdapters
}
