package configs

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/mohamedveron/RAG-TEST/cmd/server/http"
	"github.com/mohamedveron/RAG-TEST/internal/pkg/datastore"
	"github.com/mohamedveron/RAG-TEST/internal/pkg/logger"
)

// Configs struct handles all dependencies required for handling configurations
type Configs struct {
	AppName              string `yaml:"appName" env:"APP_NAME" envDefault:"rag-chatbot"`
	Version              string `yaml:"version" env:"APP_VERSION" envDefault:"v0.1.0"`
	ServiceAccountBase64 string `yaml:"serviceAccountBase64" env:"SERVICE_ACCOUNT_BASE64"`
	Environment          string `yaml:"goenv" env:"GOENV"`
	OpenAIAPIKey         string `yaml:"openaiApiKey" env:"OPENAI_API_KEY"`
	OpenAiSecretName     string `env:"OPEN_AI_SECRET_NAME" envDefault:""`
}

// HTTP returns the configuration required for HTTP package
func (cfg *Configs) HTTP() (*http.Config, error) {
	envPort := os.Getenv("PORT")
	if envPort == "" {
		envPort = "9090"
	}

	port, err := strconv.Atoi(envPort)
	if err != nil {
		logger.Error("wrong port provided", envPort)
	}

	return &http.Config{
		Port:         port,
		ReadTimeout:  time.Second * 5,
		WriteTimeout: time.Second * 5,
		//DialTimeout:       time.Second * 3,
	}, nil
}

// Datastore returns datastore configuration
func (cfg *Configs) Datastore() (*datastore.Config, error) {
	host := os.Getenv("POSTGRES_HOST")
	if host == "" {
		host = "localhost" // Default to localhost for local development
	}

	port := os.Getenv("POSTGRES_PORT")
	if port == "" {
		port = "5432"
	}

	dbName := os.Getenv("POSTGRES_DB")
	if dbName == "" {
		dbName = "go_app"
	}

	username := os.Getenv("POSTGRES_USER")
	if username == "" {
		username = "root"
	}

	password := os.Getenv("POSTGRES_PASSWORD")
	if password == "" {
		password = "123321"
	}

	return &datastore.Config{
		Host:   host,
		Port:   port,
		Driver: "postgres",

		StoreName: dbName,
		Username:  username,
		Password:  password,

		SSLMode: "",

		ConnPoolSize: 10,
		ReadTimeout:  time.Second * 5,
		WriteTimeout: time.Second * 5,
		IdleTimeout:  time.Second * 60,
		DialTimeout:  time.Second * 10,
	}, nil
}

func (cfg *Configs) AppFullname() string {
	return fmt.Sprintf("%s%s", cfg.AppName, cfg.Version)
}

// OpenAI returns OpenAI configuration
func (cfg *Configs) OpenAI() (string, error) {
	apiKey := cfg.OpenAIAPIKey
	if apiKey == "" {
		return "", fmt.Errorf("OPENAI_API_KEY environment variable is required")
	}
	return apiKey, nil
}

// New returns an instance of Config with all the required dependencies initialized
func New() (*Configs, error) {
	cfg := &Configs{}

	// Load OpenAI API key from environment
	cfg.OpenAIAPIKey = os.Getenv("OPENAI_API_KEY")

	cfg.OpenAiSecretName = os.Getenv("OPEN_AI_SECRET_NAME")

	return cfg, nil
}
