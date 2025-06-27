package config

import (
	"flag"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"

	"github.com/KeplorStudios/keplor-core/internal/common/errors"
	"github.com/spf13/viper"
)

var configFlagsOnce sync.Once

// Config holds app config.
type Config struct {
	Port            string
	DatabaseURL     string
	SMTPHost        string
	SMTPPort        string
	SMTPUser        string
	SMTPPassword    string
	SMTPFrom        string
	ShutdownTimeout int
	JWTSecret       string
}

// ReloadableConfig wraps Config and allows live reload.
type ReloadableConfig struct {
	*Config
	mu sync.RWMutex
}

func (c *ReloadableConfig) load(path string) error {
	viper.SetConfigFile(path)
	viper.AutomaticEnv()
	if err := viper.ReadInConfig(); err != nil {
		return err
	}
	cfg, err := parseConfig()
	if err != nil {
		return err
	}
	c.mu.Lock()
	c.Config = cfg
	c.mu.Unlock()
	return nil
}

func parseConfig() (*Config, error) {
	finalPort := viper.GetString("port")
	finalDB := viper.GetString("database_url")
	smtpHost := viper.GetString("smtp_host")
	smtpPort := viper.GetString("smtp_port")
	smtpUser := viper.GetString("smtp_user")
	smtpPassword := viper.GetString("smtp_pass")
	smtpFrom := viper.GetString("smtp_from")
	shutdownTimeoutStr := viper.GetString("shutdown_timeout")
	jwtSecret := viper.GetString("jwt_secret")
	env := viper.GetString("env")
	missing := []string{}
	if finalPort == "" {
		missing = append(missing, "PORT")
	}
	if finalDB == "" {
		missing = append(missing, "DATABASE_URL")
	}
	if smtpHost == "" {
		missing = append(missing, "SMTP_HOST")
	}
	if smtpPort == "" {
		missing = append(missing, "SMTP_PORT")
	}
	if smtpFrom == "" {
		missing = append(missing, "SMTP_FROM")
	}
	if jwtSecret == "" {
		missing = append(missing, "JWT_SECRET")
	}
	if env != "development" && env != "dev" && env != "test" {
		if smtpUser == "" {
			missing = append(missing, "SMTP_USER")
		}
		if smtpPassword == "" {
			missing = append(missing, "SMTP_PASS")
		}
	}
	if len(missing) > 0 {
		return nil, errors.NewHTTPError(http.StatusBadRequest, "missing required environment variables: "+strings.Join(missing, ", "), nil)
	}
	if _, err := strconv.Atoi(finalPort); err != nil {
		return nil, errors.NewHTTPError(http.StatusBadRequest, "PORT must be a number", err)
	}
	if _, err := url.ParseRequestURI(finalDB); err != nil {
		return nil, errors.NewHTTPError(http.StatusBadRequest, "DATABASE_URL must be a valid URL", err)
	}
	shutdownTimeout := 0
	if shutdownTimeoutStr != "" {
		var err error
		shutdownTimeout, err = strconv.Atoi(shutdownTimeoutStr)
		if err != nil {
			return nil, errors.NewHTTPError(http.StatusBadRequest, "invalid SHUTDOWN_TIMEOUT", err)
		}
	}
	return &Config{
		Port:            finalPort,
		DatabaseURL:     finalDB,
		SMTPHost:        smtpHost,
		SMTPPort:        smtpPort,
		SMTPUser:        smtpUser,
		SMTPPassword:    smtpPassword,
		SMTPFrom:        smtpFrom,
		ShutdownTimeout: shutdownTimeout,
		JWTSecret:       jwtSecret,
	}, nil
}

// LoadConfig loads config from env or flags and watches for SIGHUP.
func LoadConfig() (*ReloadableConfig, error) {
	var path string
	configFlagsOnce.Do(func() {
		ptr := flag.String("config", "configs/config.yaml", "config file path")
		if !flag.Parsed() {
			flag.Parse()
		}
		path = *ptr
	})

	rc := &ReloadableConfig{}
	if err := rc.load(path); err != nil {
		return nil, errors.NewHTTPError(http.StatusBadRequest, "failed to read config", err)
	}

	go func() {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGHUP)
		for range sig {
			_ = rc.load(path)
		}
	}()

	return rc, nil
}
