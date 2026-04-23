package config

import (
	"fmt"
	"strings"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

// Config contiene toda la configuración del servicio leída desde variables de entorno.
type Config struct {
	Port           string   `mapstructure:"PORT"`
	AppEnv         string   `mapstructure:"APP_ENV"`
	RedisURL       string   `mapstructure:"REDIS_URL"`
	JWTSecret      string   `mapstructure:"JWT_SECRET"`
	AllowedOrigins []string `mapstructure:"ALLOWED_ORIGINS"`
}

// envKeys son las variables que Unmarshal debe rellenar desde el entorno.
// viper.Unmarshal no lee env vars automáticamente — hay que enlazarlas con BindEnv.
var envKeys = []string{
	"PORT",
	"APP_ENV",
	"REDIS_URL",
	"JWT_SECRET",
	"ALLOWED_ORIGINS",
}

// Load carga la configuración desde .env (si existe) y las variables de entorno del sistema.
// Las variables de entorno del sistema tienen prioridad sobre las del archivo .env.
func Load() (*Config, error) {
	_ = godotenv.Load()

	viper.AutomaticEnv()
	for _, k := range envKeys {
		_ = viper.BindEnv(k)
	}

	viper.SetDefault("PORT", "8080")
	viper.SetDefault("APP_ENV", "local")

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}

	// ALLOWED_ORIGINS llega como string separado por comas desde el .env.
	if len(cfg.AllowedOrigins) == 0 {
		if raw := viper.GetString("ALLOWED_ORIGINS"); raw != "" {
			for _, o := range strings.Split(raw, ",") {
				if trimmed := strings.TrimSpace(o); trimmed != "" {
					cfg.AllowedOrigins = append(cfg.AllowedOrigins, trimmed)
				}
			}
		}
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func (c *Config) validate() error {
	if c.JWTSecret == "" {
		return fmt.Errorf("JWT_SECRET is required")
	}
	if c.RedisURL == "" {
		return fmt.Errorf("REDIS_URL is required")
	}
	return nil
}

func (c *Config) IsProduction() bool {
	return c.AppEnv == "production"
}
