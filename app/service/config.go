package main

import (
	"crypto/tls"
	"crypto/x509"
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
	ListenAddr string `yaml:"listen-addr"`
	LogLevel   string `yaml:"log-level"`
	logLevel   slog.Level
	LogFile    string     `yaml:"log-file"`
	TLS        *TlsConfig `yaml:"tls"`
}

type TlsConfig struct {
	Disabled      bool   `yaml:"disabled"`
	CACertPem     string `yaml:"ca-cert-pem"`
	ServerCertPem string `yaml:"server-cert-pem"`
	ServerKeyFile string `yaml:"server-key-file"`
	EnableTLS12   bool   `yaml:"enable-tls12"`
	EnableTLS11   bool   `yaml:"enable-tls11"`

	certPool      *x509.CertPool
	tlsMinVersion tls.SignatureScheme
	tlsMaxVersion tls.SignatureScheme
}

func (c *ServiceConfig) SlogLogLevel() slog.Leveler {
	return c.logLevel
}

func (c *ServiceConfig) TLSEnabled() bool {
	return c.TLS != nil && !c.TLS.Disabled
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
	if err != nil {
		conf, err = readNamedConfig(configFile)
		if err != nil {
			return nil, fmt.Errorf("failed to read configuration file '%s': %w", configFile, err)
		}
	}
	if len(conf.LogFile) == 0 {
		conf.LogFile = logPath
	}
	conf.ListenAddr = listenAddr(conf)
	conf.logLevel = logLevel(conf)
	if conf.TLSEnabled() {
		if len(conf.TLS.ServerCertPem) == 0 {
			return nil, fmt.Errorf("server cert file is required")
		}
		if len(conf.TLS.ServerKeyFile) == 0 {
			return nil, fmt.Errorf("server key file is required")
		}
		var pool *x509.CertPool
		if len(conf.TLS.CACertPem) > 0 {
			pool = x509.NewCertPool()
			caFileBytes, err := os.ReadFile(conf.TLS.CACertPem)
			if err != nil {
				return nil, fmt.Errorf("failed to read CA cert file: %w", err)
			}
			if ok := pool.AppendCertsFromPEM(caFileBytes); !ok {
				return nil, fmt.Errorf("no certs found in CA cert file '%s'", conf.TLS.CACertPem)
			}
		} else {
			pool, err = x509.SystemCertPool()
			if err != nil {
				return nil, fmt.Errorf("failed to load system cert pool: %w", err)
			}
		}
		conf.TLS.certPool = pool
		tlsVersions := []tls.SignatureScheme{
			tls.VersionTLS13,
		}
		if conf.TLS.EnableTLS12 {
			tlsVersions = append(tlsVersions, tls.VersionTLS12)
		}
		if conf.TLS.EnableTLS11 {
			tlsVersions = append(tlsVersions, tls.VersionTLS11)
		}
		for _, ver := range tlsVersions {
			conf.TLS.tlsMinVersion = min(ver, conf.TLS.tlsMinVersion)
			conf.TLS.tlsMaxVersion = max(ver, conf.TLS.tlsMaxVersion)
		}
	}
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
