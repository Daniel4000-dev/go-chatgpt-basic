package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

func main() {
	// Load environment variables from .env
	if err := godotenv.Load(".env"); err != nil {
		log.Fatalf("❌ Could not load .env file: %v", err)
	}

	apiKey := os.Getenv("OPENAI_API_KEY")

	// Debug: print the first few chars of the API key (NEVER print full)
	if apiKey == "" {
		log.Fatal("❌ No OPENAI_API_KEY found in .env")
	} else {
		fmt.Printf("✅ Loaded API key prefix: %s********\n", apiKey[:7])
	}
	// Create new OpenAI client
	client := openai.NewClient(option.WithAPIKey(apiKey))

	// Create a chat completion request
	chatCompletion, err := client.Chat.Completions.New(context.TODO(), openai.ChatCompletionNewParams{
		Model: openai.ChatModelGPT4oMini,
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.UserMessage("The first thing you should know about golang is that it is statically typed"),
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	// Print the model’s reply
	fmt.Println(chatCompletion.Choices[0].Message.Content)
}
