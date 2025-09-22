package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	ExaAPIKey      string
	OpenAIAPIKey   string
	OpenAIBaseURL  string
	NewsletterName string
	OpenAIModel    string
	SMTPHost       string
	SMTPPort       string
	SMTPUsername   string
	SMTPPassword   string
	EmailFrom      string
	EmailTo        string
}

func Load() (*Config, error) {
	godotenv.Load()

	return &Config{
		ExaAPIKey:      os.Getenv("EXA_API_KEY"),
		OpenAIAPIKey:   os.Getenv("ZETTEL_LLM_KEY"),
		OpenAIBaseURL:  getEnvWithDefault("OPENAI_BASE_URL", "https://api.openai.com/v1"),
		NewsletterName: getEnvWithDefault("NEWSLETTER_NAME", "Blue Jays Daily"),
		OpenAIModel:    getEnvWithDefault("OPENAI_MODEL", "openai/gpt-5"),
		SMTPHost:       getEnvWithDefault("SMTP_HOST", "smtp.fastmail.com"),
		SMTPPort:       getEnvWithDefault("SMTP_PORT", "465"),
		SMTPUsername:   os.Getenv("SMTP_USERNAME"),
		SMTPPassword:   os.Getenv("SMTP_PASSWORD"),
		EmailFrom:      os.Getenv("EMAIL_FROM"),
		EmailTo:        os.Getenv("EMAIL_TO"),
	}, nil
}

func getEnvWithDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
