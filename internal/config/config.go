// Package config memuat konfigurasi aplikasi memakai Viper.
//
// Urutan prioritas: environment variable > file .env > default.
// File .env opsional; kalau tidak ada, aplikasi tetap jalan dengan default
// yang cocok untuk docker-compose di repo ini.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	AppEnv          string
	Address         string
	DatabaseURL     string
	DBMaxConns      int32
	DBDebug         bool
	ShutdownTimeout time.Duration
}

func Load() (Config, error) {
	v := viper.New()
	v.SetConfigFile(".env")
	v.SetConfigType("env")
	v.AutomaticEnv()
	setDefaults(v)

	if err := v.ReadInConfig(); err != nil {
		var notFound viper.ConfigFileNotFoundError
		if !errors.Is(err, fs.ErrNotExist) && !errors.As(err, &notFound) {
			return Config{}, fmt.Errorf("baca file konfigurasi: %w", err)
		}
	}

	appPort, err := validPort(v.GetInt("app_port"), v.GetString("app_port"), "APP_PORT")
	if err != nil {
		return Config{}, err
	}

	dsn, err := databaseURL(v)
	if err != nil {
		return Config{}, err
	}

	shutdown := v.GetDuration("shutdown_timeout")
	if shutdown <= 0 {
		shutdown = 10 * time.Second
	}

	return Config{
		AppEnv:          v.GetString("app_env"),
		Address:         ":" + strconv.Itoa(appPort),
		DatabaseURL:     dsn,
		DBMaxConns:      int32(max(v.GetInt("db_max_conns"), 1)),
		DBDebug:         v.GetBool("db_debug"),
		ShutdownTimeout: shutdown,
	}, nil
}

func setDefaults(v *viper.Viper) {
	v.SetDefault("app_env", "development")
	v.SetDefault("app_port", 8080)
	v.SetDefault("shutdown_timeout", "10s")

	v.SetDefault("db_url", "")
	v.SetDefault("db_host", "127.0.0.1")
	v.SetDefault("db_port", 5432)
	v.SetDefault("db_user", "postgres")
	v.SetDefault("db_password", "postgres")
	v.SetDefault("db_name", "hello")
	v.SetDefault("db_sslmode", "disable")
	v.SetDefault("db_max_conns", 10)
	v.SetDefault("db_debug", false)
}

func databaseURL(v *viper.Viper) (string, error) {
	if raw := strings.TrimSpace(v.GetString("db_url")); raw != "" {
		if _, err := url.ParseRequestURI(raw); err != nil {
			return "", fmt.Errorf("DB_URL tidak valid: %w", err)
		}
		return raw, nil
	}

	port, err := validPort(v.GetInt("db_port"), v.GetString("db_port"), "DB_PORT")
	if err != nil {
		return "", err
	}

	u := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(v.GetString("db_user"), v.GetString("db_password")),
		Host:   net.JoinHostPort(v.GetString("db_host"), strconv.Itoa(port)),
		Path:   "/" + v.GetString("db_name"),
	}
	q := u.Query()
	q.Set("sslmode", v.GetString("db_sslmode"))
	u.RawQuery = q.Encode()

	return u.String(), nil
}

func validPort(port int, raw, key string) (int, error) {
	if port < 1 || port > 65535 {
		return 0, fmt.Errorf("%s tidak valid: %q", key, raw)
	}
	return port, nil
}
