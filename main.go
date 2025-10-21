package main

import (
	"context"
	"fmt"
	"log"
	"github.com/joho/godotenv"
	"github.com/openai/openai-go/v3/option"
	"github.com/openai/openai-go/v3"
)

func main() {
	// Load environment variables from .env
	godotenv.Load(".env")
	apiKey := option.WithAPIKey("API_KEY"); // defaults to os.LookupEnv("OPENAI_API_KEY")
	

	// Create new OpenAI client
	client := openai.NewClient(apiKey)

	// Create a chat completion request
	chatCompletion, err := client.Chat.Completions.New(context.TODO(), openai.ChatCompletionNewParams{
		Model: openai.ChatModelGPT4Turbo2024_04_09,
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.UserMessage("Say this is a test"),

		},
	})
	if err != nil {
		log.Fatal(err)
	}

	// Print the model’s reply
	fmt.Println(chatCompletion.Choices[0].Message.Content)
}
