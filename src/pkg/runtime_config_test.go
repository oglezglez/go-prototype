package config

import (
	"testing"
	"time"
)

func TestGetConfigSupportsEnvironmentOverrides(t *testing.T) {
	t.Setenv("APP_HTTP_PORT", "9090")
	t.Setenv("APP_GREETING_MESSAGE", "Hola")
	t.Setenv("APP_LOGGING_FORMAT", "text")
	t.Setenv("APP_INBOUND_ADAPTERS", "http,grpc")
	t.Setenv("APP_GRPC_PORT", "9091")
	t.Setenv("APP_HTTP_OAUTH2_ENABLED", "true")
	t.Setenv("APP_HTTP_OAUTH2_INTROSPECTION_URL", "http://auth.local/introspect")
	t.Setenv("APP_HTTP_OAUTH2_REQUIRED_SCOPES", "read,repository")
	t.Setenv("APP_OUTBOUND_ADAPTER", "postgres")
	t.Setenv("APP_OUTBOUND_POSTGRES_HOST", "db.internal")
	t.Setenv("APP_OUTBOUND_POSTGRES_PORT", "5433")
	t.Setenv("APP_OUTBOUND_POSTGRES_DATABASE", "prototype")
	t.Setenv("APP_OUTBOUND_MONGODB_URI", "mongodb://mongo.local:27017")
	t.Setenv("APP_OUTBOUND_MONGODB_DATABASE", "prototype")
	t.Setenv("APP_OUTBOUND_MONGODB_COLLECTION", "repository_items")

	viperCfg := GetConfig()
	httpCfg := GetHTTPConfig(viperCfg)
	greetingCfg := GetGreetingConfig(viperCfg)
	inboundCfg := GetInboundConfig(viperCfg)
	grpcCfg := GetGRPCConfig(viperCfg)
	oauth2Cfg := GetOAuth2Config(viperCfg)
	outboundCfg := GetOutboundConfig(viperCfg)
	postgresCfg := GetPostgresConfig(viperCfg)
	mongoCfg := GetMongoConfig(viperCfg)

	if httpCfg.Port != 9090 {
		t.Fatalf("expected http port 9090, got %d", httpCfg.Port)
	}

	if greetingCfg.Message != "Hola" {
		t.Fatalf("expected greeting message Hola, got %q", greetingCfg.Message)
	}

	if viperCfg.GetString("logging.format") != "text" {
		t.Fatalf("expected logging format text, got %q", viperCfg.GetString("logging.format"))
	}

	if len(inboundCfg.Adapters) != 2 || inboundCfg.Adapters[0] != "http" || inboundCfg.Adapters[1] != "grpc" {
		t.Fatalf("expected inbound adapters [http grpc], got %v", inboundCfg.Adapters)
	}

	if grpcCfg.Port != 9091 {
		t.Fatalf("expected grpc port 9091, got %d", grpcCfg.Port)
	}

	if !oauth2Cfg.Enabled {
		t.Fatal("expected oauth2 to be enabled")
	}

	if oauth2Cfg.IntrospectionURL != "http://auth.local/introspect" {
		t.Fatalf("expected oauth2 introspection url http://auth.local/introspect, got %q", oauth2Cfg.IntrospectionURL)
	}

	if outboundCfg.Adapter != "postgres" {
		t.Fatalf("expected outbound adapter postgres, got %q", outboundCfg.Adapter)
	}

	if postgresCfg.Host != "db.internal" || postgresCfg.Port != 5433 {
		t.Fatalf("expected postgres host/port db.internal:5433, got %s:%d", postgresCfg.Host, postgresCfg.Port)
	}

	if mongoCfg.URI != "mongodb://mongo.local:27017" || mongoCfg.Database != "prototype" {
		t.Fatalf("expected mongodb uri/database mongodb://mongo.local:27017/prototype, got %s/%s", mongoCfg.URI, mongoCfg.Database)
	}
}

func TestGetInboundConfigSupportsLegacyAdapterKey(t *testing.T) {
	t.Setenv("APP_INBOUND_ADAPTER", "grpc")

	viperCfg := GetConfig()
	inboundCfg := GetInboundConfig(viperCfg)

	if len(inboundCfg.Adapters) != 1 || inboundCfg.Adapters[0] != "grpc" {
		t.Fatalf("expected inbound adapters [grpc], got %v", inboundCfg.Adapters)
	}
}

func TestPostgresConnectionString(t *testing.T) {
	cfg := PostgresConfig{
		Host:     "localhost",
		Port:     5432,
		User:     "postgres",
		Password: "secret",
		Database: "go_prototype",
		SSLMode:  "disable",
	}

	connectionString := cfg.ConnectionString()
	expected := "postgres://postgres:secret@localhost:5432/go_prototype?sslmode=disable"
	if connectionString != expected {
		t.Fatalf("expected connection string %q, got %q", expected, connectionString)
	}
}

func TestGetHTTPConfigUsesDefaults(t *testing.T) {
	viperCfg := GetConfig()
	httpCfg := GetHTTPConfig(viperCfg)

	if httpCfg.Host != "0.0.0.0" {
		t.Fatalf("expected default host 0.0.0.0, got %q", httpCfg.Host)
	}

	if httpCfg.Port != 8080 {
		t.Fatalf("expected default port 8080, got %d", httpCfg.Port)
	}

	if httpCfg.ReadTimeout != 5*time.Second {
		t.Fatalf("expected read timeout 5s, got %s", httpCfg.ReadTimeout)
	}
}
