package config

import (
	"fmt"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv            string `env:"APP_ENV" envDefault:"development"`
	AppPort           string `env:"APP_PORT" envDefault:"8080"`
	PublicBaseURL     string `env:"APP_PUBLIC_BASE_URL" envDefault:"http://localhost:8080"`
	DBDSN             string `env:"DB_DSN,required"`
	JWTSignerKey      string `env:"JWT_SIGNER_KEY,required"`
	AccessTTLMinutes  int    `env:"JWT_ACCESS_TTL_MINUTES" envDefault:"60"`
	RefreshTTLHours   int    `env:"JWT_REFRESH_TTL_HOURS" envDefault:"100"`
	UploadDir         string `env:"UPLOAD_DIR" envDefault:"./uploads"`
	QRPayload         string `env:"QR_PAYLOAD" envDefault:"url"` // "url" or "text"
	CORSOrigin        string `env:"CORS_ORIGIN" envDefault:"*"`
	SeedAdminPassword string `env:"SEED_ADMIN_PASSWORD"`
}

func Load() (Config, error) {
	_ = godotenv.Overload()
	var cfg Config
	if err := env.Parse(&cfg); err != nil {
		return cfg, fmt.Errorf("parse config: %w", err)
	}
	return cfg, nil
}
