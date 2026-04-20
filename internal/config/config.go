package config

import (
	"fmt"
	"log"

	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	DBHost     string `envconfig:"DB_HOST" required:"true"`
	DBPort     string `envconfig:"DB_PORT" required:"true"`
	DBUser     string `envconfig:"DB_USER" required:"true"`
	DBPassword string `envconfig:"DB_PASSWORD" required:"true"`
	DBName     string `envconfig:"DB_NAME" required:"true"`
	AMQPURL    string `envconfig:"AMQP_URL" required:"true"`
	QueueName  string `envconfig:"QUEUE_NAME" required:"true"`
	Workers    int    `envconfig:"WORKERS" required:"true"`
}

func Load(filenams ...string) *Config {
	if err := godotenv.Load(filenams...); err != nil {
		log.Printf("warning: .env file not found, using environment variables only")
	}
	var cfg Config
	if err := envconfig.Process("", &cfg); err != nil {
		log.Fatalf("error: failed to process environment variables: %v", err)
	}
	return &cfg
}

func (c *Config) DSN() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		c.DBUser, c.DBPassword, c.DBHost, c.DBPort, c.DBName)
}
