package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"sports-newsletter/config"
	"sports-newsletter/email"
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

	if cfg.SMTPUsername != "" && cfg.SMTPPassword != "" && cfg.EmailFrom != "" && cfg.EmailTo != "" {
		emailSender := email.NewSender(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUsername, cfg.SMTPPassword, cfg.EmailFrom)

		subject := fmt.Sprintf("%s - %s", cfg.NewsletterName, today.Format("January 2, 2006"))

		fmt.Println("Sending newsletter via email...")
		err = emailSender.SendEmail(cfg.EmailTo, subject, newsletterContent)
		if err != nil {
			log.Printf("Failed to send email: %v", err)
		} else {
			fmt.Printf("Newsletter sent successfully to %s\n", cfg.EmailTo)
		}
	} else {
		fmt.Println("Email configuration incomplete, skipping email send")
	}

}
