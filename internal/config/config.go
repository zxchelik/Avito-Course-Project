package config

import (
	"flag"
	"fmt"
	"github.com/ilyakaznacheev/cleanenv"
	"github.com/joho/godotenv"
	"log"
	"os"
	"time"
)

type Config struct {
	Env      string `yaml:"env" env-default:"local" env-required:"true"`
	Postgres `yaml:"postgres"`
	Server   `yaml:"server"`
}

type Postgres struct {
	Host     string `yaml:"host" env-default:"localhost" env-required:"true"`
	Port     string `yaml:"port" env-default:"5432" env-required:"true"`
	Username string `yaml:"user" env-default:"postgres" env-required:"true"`
	Password string `yaml:"password" env-default:"postgres" env-required:"true"`
}

type Server struct {
	Host            string        `yaml:"host" env:"HOST" env-default:"localhost" env-required:"true"`
	Port            int           `yaml:"port" env:"PORT" env-default:"8000" env-required:"true"`
	Timeout         time.Duration `yaml:"timeout" env-default:"5s"`
	IdleTimeout     time.Duration `yaml:"idle_timeout" env-default:"60s"`
	ShutdownTimeout time.Duration `yaml:"shutdown_timeout" env-default:"5s"`
}

func (s *Server) Address() string {
	return fmt.Sprintf("%s:%d", s.Host, s.Port)
}

func MustLoad() *Config {
	_ = godotenv.Load()

	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		log.Fatal("CONFIG_PATH environment variable not set")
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

	return &config
}
