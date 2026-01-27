package application

import (
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/Avito-courses/course-go-avito-zxchelik.git/pkg/logger"
	"github.com/ilyakaznacheev/cleanenv"
	"github.com/joho/godotenv"
)

type Config struct {
	Env          logger.EnvString `yaml:"env" env-default:"local" env-required:"true"`
	Postgres     Postgres         `yaml:"postgres"`
	Server       Server           `yaml:"server"`
	Pprof        Pprof            `yaml:"pprof"`
	OrderGateway OrderGateway     `yaml:"order_gateway"`
	RateLimiter  RateLimiter      `yaml:"rate_limiter"`
	Kafka        Kafka            `yaml:"kafka"`
	Features     Features         `yaml:"features"`
}

type Postgres struct {
	Host              string        `yaml:"host" env:"POSTGRES_HOST" env-required:"true"`
	Port              string        `yaml:"port" env:"POSTGRES_PORT" env-required:"true"`
	Username          string        `yaml:"user" env:"POSTGRES_USER" env-required:"true"`
	Password          string        `yaml:"password" env:"POSTGRES_PASSWORD" env-required:"true"`
	Database          string        `yaml:"database" env:"POSTGRES_DB" env-required:"true"`
	MaxConns          int32         `yaml:"maxConns" env-required:"true"`
	MinConns          int32         `yaml:"minConns" env-required:"true"`
	MaxConnLifetime   time.Duration `yaml:"maxConnLifetime" env-required:"true"`
	MaxConnIdleTime   time.Duration `yaml:"maxConnIdleTime" env-required:"true"`
	HealthCheckPeriod time.Duration `yaml:"healthCheckPeriod" env-required:"true"`
}

func (p *Postgres) DSN() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s", p.Username, p.Password, p.Host, p.Port, p.Database)
}

type Server struct {
	Host            string        `yaml:"host" env:"HOST" env-required:"true"`
	Port            int           `yaml:"port" env:"PORT"  env-required:"true"`
	Timeout         time.Duration `yaml:"timeout"`
	IdleTimeout     time.Duration `yaml:"idle_timeout"`
	ShutdownTimeout time.Duration `yaml:"shutdown_timeout"`
	DeliveryCheck   time.Duration `yaml:"delivery_check_interval" env:"DELIVERY_CHECK_INTERVAL"`
}

func (s *Server) Address() string {
	return fmt.Sprintf("%s:%d", s.Host, s.Port)
}

type Pprof struct {
	Enabled  bool   `yaml:"enabled" env:"PPROF_ENABLED" env-default:"false"`
	Host     string `yaml:"host" env:"PPROF_HOST" env-default:"127.0.0.1"`
	Port     int    `yaml:"port" env:"PPROF_PORT" env-default:"6060"`
	User     string `yaml:"user" env:"PPROF_USER" env-default:""`
	Password string `yaml:"password" env:"PPROF_PASSWORD" env-default:""`
}

func (p *Pprof) Address() string {
	return fmt.Sprintf("%s:%d", p.Host, p.Port)
}

type OrderGateway struct {
	Host         string `yaml:"host" env:"ORDER_SERVICE_HOST" env-default:"localhost"`
	GRPCPort     int    `yaml:"grpc_port" env:"ORDER_SERVICE_GRPC_PORT" env-default:"50051"`
	HTTPPort     int    `yaml:"http_port" env:"ORDER_SERVICE_HTTP_PORT" env-default:"8080"`
	VerifyStatus bool   `yaml:"verify_status" env:"ORDER_GATEWAY_VERIFY_STATUS" env-default:"true"`
	Retry        Retry  `yaml:"retry"`
}

type Retry struct {
	Enabled     bool          `yaml:"enabled" env:"ORDER_GATEWAY_RETRY_ENABLED" env-default:"true"`
	MaxAttempts int           `yaml:"max_attempts" env:"ORDER_GATEWAY_RETRY_MAX_ATTEMPTS" env-default:"3"`
	BaseDelay   time.Duration `yaml:"base_delay" env:"ORDER_GATEWAY_RETRY_BASE_DELAY" env-default:"150ms"`
	MaxDelay    time.Duration `yaml:"max_delay" env:"ORDER_GATEWAY_RETRY_MAX_DELAY" env-default:"800ms"`
}

type RateLimiter struct {
	Enabled bool    `yaml:"enabled" env:"RATE_LIMIT_ENABLED" env-default:"true"`
	Mode    string  `yaml:"mode" env:"RATE_LIMIT_MODE" env-default:"ip"`
	RPS     float64 `yaml:"rps" env:"RATE_LIMIT_RPS" env-default:"5"`
	Burst   int     `yaml:"burst" env:"RATE_LIMIT_BURST" env-default:"5"`
}

type Kafka struct {
	Brokers       string `yaml:"brokers" env:"KAFKA_BROKERS" env-default:"localhost:9092"`
	OrderTopic    string `yaml:"order_topic" env:"KAFKA_ORDER_TOPIC" env-default:"order.status.changed"`
	ConsumerGroup string `yaml:"consumer_group" env:"KAFKA_CONSUMER_GROUP" env-default:"service-courier"`
	Enabled       bool   `yaml:"enabled" env:"KAFKA_ENABLED" env-default:"true"`
}

type Features struct {
	OrderPollingEnabled bool `yaml:"order_polling_enabled" env:"ORDER_POLLING_ENABLED" env-default:"false"`
}

func MustLoad() *Config {
	_ = godotenv.Load()

	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		configPath = "configs/server/default.yaml"
	}

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		log.Fatalf("CONFIG_PATH does not exist: %s", configPath)
	}

	var config Config

	// Чтение YAML и ENV
	if err := cleanenv.ReadConfig(configPath, &config); err != nil {
		log.Fatalf("Error loading config: %s", err)
	}
	_ = cleanenv.ReadEnv(&config)

	// Парсинг CLI флагов
	portFlag := flag.Int("port", config.Server.Port, "HTTP server port")
	hostFlag := flag.String("host", config.Server.Host, "HTTP server host")
	flag.Parse()

	config.Server.Port = *portFlag
	config.Server.Host = *hostFlag
	if config.Server.DeliveryCheck == 0 {
		config.Server.DeliveryCheck = 10 * time.Second
	}

	return &config
}
