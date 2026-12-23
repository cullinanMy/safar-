package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/joho/godotenv"
)

const (
	defaultConfigName = "config.yml"
)

type Config struct {
	App           App           `yaml:"app"`
	HTTP          HTTP          `yaml:"http"`
	Database      Database      `yaml:"database"`
	Auth          Auth          `yaml:"auth"`
	Telegram      Telegram      `yaml:"telegram"`
	Observability Observability `yaml:"observability"`
	Integrations  Integrations  `yaml:"integrations"`
	Media         Media         `yaml:"media"`
}

// Media: profile and car photos. Storage "disk" (default) keeps files in Dir;
// "minio" uses integrations.minio (bucket must be reachable at start).
type Media struct {
	Storage string `yaml:"storage" env:"MEDIA_STORAGE" env-default:"disk"`
	Dir     string `yaml:"dir" env:"MEDIA_DIR" env-default:"./data/media"`
	// TutorialsDir: qo'llanma videolari (<name>.mp4). Bo'sh yoki fayllar yo'q — videolar o'chiq.
	TutorialsDir string `yaml:"tutorials_dir" env:"TUTORIALS_DIR" env-default:"./media/tutorials"`
}

type App struct {
	Name        string `yaml:"name" env:"APP_NAME" env-default:"ai-native-backend-go-echo-template"`
	Environment string `yaml:"environment" env:"APP_ENV" env-default:"local"`
	Version     string `yaml:"version" env:"APP_VERSION" env-default:"0.1.0"`
}

type HTTP struct {
	Host            string    `yaml:"host" env:"HTTP_HOST" env-default:"0.0.0.0"`
	Port            int       `yaml:"port" env:"HTTP_PORT" env-default:"8080"`
	ReadTimeoutSec  int       `yaml:"read_timeout_sec" env:"HTTP_READ_TIMEOUT_SEC" env-default:"15"`
	WriteTimeoutSec int       `yaml:"write_timeout_sec" env:"HTTP_WRITE_TIMEOUT_SEC" env-default:"15"`
	IdleTimeoutSec  int       `yaml:"idle_timeout_sec" env:"HTTP_IDLE_TIMEOUT_SEC" env-default:"30"`
	CORSOrigins     []string  `yaml:"cors_origins" env:"HTTP_CORS_ORIGINS" env-separator:"," env-default:"http://localhost:3000"`
	RateLimit       RateLimit `yaml:"rate_limit"`
}

type RateLimit struct {
	Global      RateLimitRule `yaml:"global" env-prefix:"HTTP_RATE_LIMIT_GLOBAL_"`
	AuthLogin   RateLimitRule `yaml:"auth_login" env-prefix:"HTTP_RATE_LIMIT_AUTH_LOGIN_"`
	AuthRefresh RateLimitRule `yaml:"auth_refresh" env-prefix:"HTTP_RATE_LIMIT_AUTH_REFRESH_"`
}

type RateLimitRule struct {
	Enabled   bool `yaml:"enabled" env:"ENABLED"`
	Requests  int  `yaml:"requests" env:"REQUESTS"`
	WindowSec int  `yaml:"window_sec" env:"WINDOW_SEC"`
}

type Database struct {
	DSN             string `yaml:"dsn" env:"DATABASE_DSN" env-required:"true"`
	MaxOpenConns    int32  `yaml:"max_open_conns" env:"DATABASE_MAX_OPEN_CONNS" env-default:"10"`
	MinIdleConns    int32  `yaml:"min_idle_conns" env:"DATABASE_MIN_IDLE_CONNS" env-default:"2"`
	MaxConnLifeMins int    `yaml:"max_conn_life_mins" env:"DATABASE_MAX_CONN_LIFE_MINS" env-default:"30"`
}

type Auth struct {
	Issuer                string `yaml:"issuer" env:"AUTH_ISSUER" env-default:"ai-native-template"`
	AccessTokenTTLMinutes int    `yaml:"access_token_ttl_minutes" env:"AUTH_ACCESS_TOKEN_TTL_MINUTES" env-default:"15"`
	RefreshTokenTTLHours  int    `yaml:"refresh_token_ttl_hours" env:"AUTH_REFRESH_TOKEN_TTL_HOURS" env-default:"720"`
	SigningKey            string `yaml:"signing_key" env:"AUTH_SIGNING_KEY" env-required:"true"`
}

type Telegram struct {
	// BotToken from @BotFather. Used to verify Mini App initData and by cmd/bot.
	BotToken string `yaml:"bot_token" env:"TELEGRAM_BOT_TOKEN"`
	// InitDataMaxAgeHours rejects initData older than this (0 disables the check).
	InitDataMaxAgeHours int `yaml:"init_data_max_age_hours" env:"TELEGRAM_INIT_DATA_MAX_AGE_HOURS" env-default:"24"`
	// WebAppURL is the HTTPS address of the Mini App frontend (bot /start button).
	WebAppURL string `yaml:"web_app_url" env:"TELEGRAM_WEB_APP_URL"`
	// DevAuth accepts "tma dev:<telegram_id>" without a signature. Only honoured when app.environment is "local".
	DevAuth bool `yaml:"dev_auth" env:"TELEGRAM_DEV_AUTH" env-default:"false"`
	// DocsEncryptionKey (64 hex chars) encrypts driver documents stored in the database.
	// Required outside local; `openssl rand -hex 32` makes one.
	DocsEncryptionKey string `yaml:"docs_encryption_key" env:"DOCS_ENCRYPTION_KEY"`
	// Notifications: the API messages people when a new listing matches theirs (needs BotToken and WebAppURL).
	Notifications bool `yaml:"notifications" env:"TELEGRAM_NOTIFICATIONS" env-default:"true"`
	// ChannelID: public channel where every new listing is posted ("@safar_elonlar" or "-100…").
	// The bot must be an admin of the channel. Empty = no channel posts.
	ChannelID string `yaml:"channel_id" env:"TELEGRAM_CHANNEL_ID"`
	// BotUsername for t.me deep links from channel posts; fetched with getMe when empty.
	BotUsername string `yaml:"bot_username" env:"TELEGRAM_BOT_USERNAME"`
	// APIBaseURL is the Bot API host; override only for tests or a local Bot API server.
	APIBaseURL string `yaml:"api_base_url" env:"TELEGRAM_API_BASE_URL" env-default:"https://api.telegram.org"`
	// AdminIDs are Telegram user ids allowed into /v1/admin (comma separated in env). Bot /myid shows yours.
	AdminIDs []int64 `yaml:"admin_ids" env:"ADMIN_TELEGRAM_IDS" env-separator:","`
}

// IsAdmin reports whether a Telegram user id is listed in AdminIDs.
func (t Telegram) IsAdmin(telegramID int64) bool {
	for _, id := range t.AdminIDs {
		if id == telegramID && id != 0 {
			return true
		}
	}
	return false
}

// NotificationsEnabled is true when matching notifications can actually be delivered.
func (t Telegram) NotificationsEnabled() bool {
	return t.Notifications && t.BotToken != "" && t.WebAppURL != ""
}

// DevAuthEnabled is true only for local development; production can never enable it by config mistake.
func (t Telegram) DevAuthEnabled(environment string) bool {
	return t.DevAuth && environment == "local"
}

type Observability struct {
	LogLevel string  `yaml:"log_level" env:"LOG_LEVEL" env-default:"info"`
	Tracing  Tracing `yaml:"tracing"`
}

type Tracing struct {
	Enabled      bool   `yaml:"enabled" env:"OBS_TRACING_ENABLED" env-default:"true"`
	OTLPEndpoint string `yaml:"otlp_endpoint" env:"OTEL_EXPORTER_OTLP_ENDPOINT"`
	OTLPInsecure bool   `yaml:"otlp_insecure" env:"OTEL_EXPORTER_OTLP_INSECURE" env-default:"true"`
	Stdout       bool   `yaml:"stdout" env:"OBS_TRACING_STDOUT" env-default:"false"`
}

type Integrations struct {
	Redis       Redis       `yaml:"redis"`
	MinIO       MinIO       `yaml:"minio"`
	Meilisearch Meilisearch `yaml:"meilisearch"`
}

type Redis struct {
	Address  string `yaml:"address" env:"REDIS_ADDRESS"`
	Username string `yaml:"username" env:"REDIS_USERNAME"`
	Password string `yaml:"password" env:"REDIS_PASSWORD"`
	DB       int    `yaml:"db" env:"REDIS_DB" env-default:"0"`
}

type MinIO struct {
	Endpoint        string `yaml:"endpoint" env:"MINIO_ENDPOINT"`
	AccessKeyID     string `yaml:"access_key_id" env:"MINIO_ACCESS_KEY_ID"`
	SecretAccessKey string `yaml:"secret_access_key" env:"MINIO_SECRET_ACCESS_KEY"`
	UseSSL          bool   `yaml:"use_ssl" env:"MINIO_USE_SSL" env-default:"false"`
	Bucket          string `yaml:"bucket" env:"MINIO_BUCKET" env-default:"app-assets"`
}

type Meilisearch struct {
	Host   string `yaml:"host" env:"MEILI_HOST"`
	APIKey string `yaml:"api_key" env:"MEILI_API_KEY"`
}

func DefaultConfigPath() string {
	if path := strings.TrimSpace(os.Getenv("CONFIG_PATH")); path != "" {
		return path
	}
	return defaultConfigName
}

func DefaultEnvPath() string {
	if path := strings.TrimSpace(os.Getenv("ENV_FILE")); path != "" {
		return path
	}
	return ".env"
}

func Load(path string) (Config, error) {
	cfg := Config{}

	if envPath := strings.TrimSpace(DefaultEnvPath()); envPath != "" {
		if _, err := os.Stat(envPath); err == nil {
			if err := godotenv.Load(envPath); err != nil {
				return cfg, fmt.Errorf("config: load %s: %w", envPath, err)
			}
		}
	}

	if path != "" {
		if _, err := os.Stat(path); err != nil {
			return cfg, fmt.Errorf("config: stat %s: %w", path, err)
		}
		if err := cleanenv.ReadConfig(path, &cfg); err != nil {
			return cfg, fmt.Errorf("config: read %s: %w", path, err)
		}
	} else if err := cleanenv.ReadEnv(&cfg); err != nil {
		return cfg, fmt.Errorf("config: read env: %w", err)
	}

	if err := cleanenv.ReadEnv(&cfg); err != nil {
		return cfg, fmt.Errorf("config: override env: %w", err)
	}

	return cfg, nil
}

func ExampleConfigPath() string {
	return filepath.Join(".", "config.yml.example")
}
