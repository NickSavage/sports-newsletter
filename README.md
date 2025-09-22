# Sports Newsletter Generator

A Go application that generates sports newsletters using Exa for news data and OpenRouter/OpenAI for content generation.

## Features

- Fetches real-time sports news using the Exa API
- Generates newsletters using AI (OpenAI-compatible APIs including OpenRouter)
- Configurable newsletter templates
- Focuses on Toronto Blue Jays and AL East content
- Supports custom base URLs for OpenAI-compatible services

## Setup

1. Copy the environment variables:
```bash
cp .env.example .env
```

2. Edit `.env` with your API keys:
```bash
EXA_API_KEY=your_exa_api_key_here
OPENAI_API_KEY=your_openrouter_api_key_here
OPENAI_BASE_URL=https://openrouter.ai/api/v1
OPENAI_MODEL=openai/gpt-4o-mini
NEWSLETTER_NAME=Blue Jays Daily Digest
```

3. Build and run:
```bash
go build
./sports-newsletter
```

## Configuration

- `EXA_API_KEY`: Your Exa API key for news fetching
- `OPENAI_API_KEY`: Your OpenAI or OpenRouter API key
- `OPENAI_BASE_URL`: Base URL for the AI service (defaults to OpenAI, set to OpenRouter URL for OpenRouter)
- `OPENAI_MODEL`: Model to use for generation
- `NEWSLETTER_NAME`: Name of your newsletter
- `OUTPUT_FILE`: Output file path (defaults to newsletter.md)

## Architecture

- `config/`: Configuration management
- `exa/`: Exa API client for news fetching
- `openai/`: OpenAI-compatible client
- `newsletter/`: Template processing and content generation
- `prompts/`: Newsletter prompt templates

The application fetches recent Blue Jays and AL East news, processes the newsletter template with real data, and generates a complete newsletter using AI.