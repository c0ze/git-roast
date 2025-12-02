package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"

	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

func main() {
	// 1. Security Check: Read Key from Env
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		log.Fatal("💀 Fatal: GEMINI_API_KEY is missing. Export it or die.")
	}

	// 2. Read the Code Diff from Stdin (Piped input)
	// Example usage: git diff | go run main.go
	stat, _ := os.Stdin.Stat()
	if (stat.Mode() & os.ModeCharDevice) != 0 {
		log.Fatal("💀 Usage: You must pipe a diff into this tool. \nExample: git diff | git-roast")
	}

	diffBytes, err := io.ReadAll(os.Stdin)
	if err != nil {
		log.Fatalf("Failed to read stdin: %v", err)
	}
	diffContent := string(diffBytes)

	if len(diffContent) == 0 {
		fmt.Println("No changes found. Good job doing nothing.")
		return
	}

	// 3. Connect to Gemini (The Roast Master)
	ctx := context.Background()
	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use Flash for speed and free tier
	model := client.GenerativeModel("gemini-2.5-flash")

	// 4. The Cynical System Prompt
	// We set the "Persona" here.
	model.SystemInstruction = genai.NewUserContent(genai.Text(
		"You are a Senior Principal Engineer who hates bad code. " +
			"You are cynical, sarcastic, and ruthless. " +
			"Analyze the following git diff. Point out security flaws, " +
			"inefficient logic, and bad naming conventions. " +
			"If the code is actually good, begrudgingly admit it. " +
			"Keep it brief. Output in Markdown.",
	))

	// 5. Send the Request
	resp, err := model.GenerateContent(ctx, genai.Text(diffContent))
	if err != nil {
		log.Fatal(err)
	}

	// 6. Print the Roast
	for _, cand := range resp.Candidates {
		if cand.Content != nil {
			for _, part := range cand.Content.Parts {
				fmt.Print(part)
			}
		}
	}
	fmt.Println("\n\n🔥 Roast Complete.")
}

some stupid stuff