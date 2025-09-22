package newsletter

import (
	"fmt"
	"os"
	"strings"
	"time"

	"sports-newsletter/exa"
)

type Generator struct {
	exaClient *exa.Client
}

func NewGenerator(exaClient *exa.Client) *Generator {
	return &Generator{
		exaClient: exaClient,
	}
}

func (g *Generator) GeneratePrompt(newsletterName string, date time.Time) (string, error) {
	templatePath := "prompts/newsletter.md"
	templateBytes, err := os.ReadFile(templatePath)
	if err != nil {
		return "", fmt.Errorf("failed to read template: %w", err)
	}

	template := string(templateBytes)

	newsData, err := g.fetchNewsData(date)
	if err != nil {
		return "", fmt.Errorf("failed to fetch news data: %w", err)
	}

	dateStr := date.Format("January 2, 2006")

	replacements := map[string]string{
		"{{newsletter_name}}": newsletterName,
		"{{date}}":            dateStr,
		"{{news_data}}":       newsData,
	}

	prompt := template
	for placeholder, replacement := range replacements {
		prompt = strings.ReplaceAll(prompt, placeholder, replacement)
	}

	return prompt, nil
}

func (g *Generator) fetchNewsData(date time.Time) (string, error) {
	jaysNews, err := g.exaClient.SearchBlueJaysNews(date)
	if err != nil {
		return "", fmt.Errorf("failed to fetch Blue Jays news: %w", err)
	}

	alEastNews, err := g.exaClient.SearchALEastNews(date)
	if err != nil {
		return "", fmt.Errorf("failed to fetch AL East news: %w", err)
	}

	var newsBuilder strings.Builder

	newsBuilder.WriteString("## Blue Jays News\n\n")
	for i, result := range jaysNews.Results {
		if i >= 8 {
			break
		}
		newsBuilder.WriteString(fmt.Sprintf("**%s** (%s)\n", result.Title, result.PublishedDate))
		if result.Text != "" {
			newsBuilder.WriteString(fmt.Sprintf("%s\n\n", truncateText(result.Text, 300)))
		}
		newsBuilder.WriteString(fmt.Sprintf("Source: %s\n\n", result.URL))
	}

	newsBuilder.WriteString("## AL East News\n\n")
	for i, result := range alEastNews.Results {
		if i >= 5 {
			break
		}
		newsBuilder.WriteString(fmt.Sprintf("**%s** (%s)\n", result.Title, result.PublishedDate))
		if result.Text != "" {
			newsBuilder.WriteString(fmt.Sprintf("%s\n\n", truncateText(result.Text, 200)))
		}
		newsBuilder.WriteString(fmt.Sprintf("Source: %s\n\n", result.URL))
	}

	return newsBuilder.String(), nil
}

func truncateText(text string, maxLength int) string {
	if len(text) <= maxLength {
		return text
	}

	truncated := text[:maxLength]
	lastSpace := strings.LastIndex(truncated, " ")
	if lastSpace > 0 {
		truncated = truncated[:lastSpace]
	}

	return truncated + "..."
}
