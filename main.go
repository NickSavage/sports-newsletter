package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"sports-newsletter/config"
	"sports-newsletter/exa"
	"sports-newsletter/newsletter"
	"sports-newsletter/openai"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	if cfg.ExaAPIKey == "" {
		log.Fatal("EXA_API_KEY is required")
	}

	if cfg.OpenAIAPIKey == "" {
		log.Fatal("OPENAI_API_KEY is required")
	}

	exaClient := exa.NewClient(cfg.ExaAPIKey)

	openaiClient := openai.NewClient(cfg.OpenAIAPIKey, cfg.OpenAIBaseURL, cfg.OpenAIModel)

	generator := newsletter.NewGenerator(exaClient)

	today := time.Now()

	fmt.Printf("Generating %s for %s...\n", cfg.NewsletterName, today.Format("January 2, 2006"))

	prompt, err := generator.GeneratePrompt(cfg.NewsletterName, today)
	if err != nil {
		log.Fatalf("Failed to generate prompt: %v", err)
	}

	fmt.Println("Fetching news data and generating newsletter...")

	newsletterContent, err := openaiClient.GenerateNewsletter(prompt)
	if err != nil {
		log.Fatalf("Failed to generate newsletter: %v", err)
	}

	outputFile := "newsletter.md"
	if envFile := os.Getenv("OUTPUT_FILE"); envFile != "" {
		outputFile = envFile
	}

	err = os.WriteFile(outputFile, []byte(newsletterContent), 0644)
	if err != nil {
		log.Fatalf("Failed to write newsletter to file: %v", err)
	}
	log.Printf(newsletterContent)

}
