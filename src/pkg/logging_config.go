package config

import (
	"log/slog"
	"os"
	"strings"

	"github.com/spf13/viper"
)

func GetLogging(viperCfg viper.Viper) *slog.Logger {
	logLevel := parseLogLevel(viperCfg.GetString("logging.level"))
	logFormat := strings.ToLower(viperCfg.GetString("logging.format"))
	addSource := viperCfg.GetBool("logging.add_source")

	handlerOptions := &slog.HandlerOptions{
		AddSource: addSource,
		Level:     logLevel,
	}

	if logFormat == "text" {
		return slog.New(slog.NewTextHandler(os.Stdout, handlerOptions))
	}

	return slog.New(slog.NewJSONHandler(os.Stdout, handlerOptions))
}

func parseLogLevel(level string) slog.Level {
	var logLevel slog.Level
	if err := logLevel.UnmarshalText([]byte(strings.ToUpper(level))); err != nil {
		return slog.LevelInfo
	}

	return logLevel
}
