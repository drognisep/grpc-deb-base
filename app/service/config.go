package main

import (
	"fmt"
	"log/slog"
	"os"
	"strings"

	"github.com/goccy/go-yaml"
)

const (
	// EnvLogLevel is the environment variable used to override the default log level. Defaults to slog.LevelWarn.
	EnvLogLevel = "LOG_LEVEL"
	// EnvListenAddr is the environment variable used to override the listener address. Defaults to ":8080".
	EnvListenAddr = "LISTEN_ADDR"

	configFile        = "service.yaml"
	localConfigFile   = "service.local.yaml"
	logPath           = "service.log"
	defaultLogLevel   = slog.LevelWarn
	defaultListenPort = ":8080"
)

type ServiceConfig struct {
	ListenAddr string `yaml:"listenAddr"`
	LogLevel   string `yaml:"logLevel"`
	logLevel   slog.Level
	LogFile    string `yaml:"logFile"`
}

func (c *ServiceConfig) SlogLogLevel() slog.Leveler {
	return c.logLevel
}

func logLevel(conf *ServiceConfig) slog.Level {
	confVal := strings.TrimSpace(strings.ToLower(conf.LogLevel))
	envVal, ok := os.LookupEnv(EnvLogLevel)
	if !ok && len(confVal) == 0 {
		return defaultLogLevel
	}
	envVal = strings.TrimSpace(strings.ToLower(envVal))

	// Environment settings take precedence.
	for _, val := range []string{envVal, confVal} {
		switch val {
		case "info":
			return slog.LevelInfo
		case "error":
			return slog.LevelError
		case "debug":
			return slog.LevelDebug
		case "warn":
			return slog.LevelWarn
		}
	}
	return defaultLogLevel
}

func listenAddr(conf *ServiceConfig) string {
	confVal := strings.TrimSpace(conf.ListenAddr)
	addr, ok := os.LookupEnv(EnvListenAddr)
	if !ok {
		if len(confVal) == 0 {
			return defaultListenPort
		}
		return confVal
	}
	return addr
}

func ReadConfig() (*ServiceConfig, error) {
	conf, err := readNamedConfig(localConfigFile)
	if err == nil {
		return conf, nil
	}
	conf, err = readNamedConfig(configFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read configuration file '%s': %w", configFile, err)
	}
	if len(conf.LogFile) == 0 {
		conf.LogFile = logPath
	}
	conf.ListenAddr = listenAddr(conf)
	conf.logLevel = logLevel(conf)
	return conf, nil
}

func readNamedConfig(path string) (*ServiceConfig, error) {
	in, err := os.Open(path) //nolint:gosec // These are only called with constants.
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = in.Close()
	}()
	var conf ServiceConfig
	if err := yaml.NewDecoder(in).Decode(&conf); err != nil {
		return nil, err
	}
	return &conf, nil
}
