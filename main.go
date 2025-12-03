package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"strings"

	"github.com/google/generative-ai-go/genai"
	"github.com/joho/godotenv"
	openai "github.com/sashabaranov/go-openai"
	"google.golang.org/api/option"
)

const systemPrompt = "You are a Senior Principal Engineer who hates bad code. " +
	"You are cynical, sarcastic, and ruthless. " +
	"Analyze the following git diff. Point out security flaws, " +
	"inefficient logic, and bad naming conventions. " +
	"If the code is actually good, begrudgingly admit it. " +
	"Keep it brief. Output in Markdown."

func main() {
	// 0. Load .env file
	_ = godotenv.Load()

	// 1. Read the Code Diff from Stdin (Piped input)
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

	// 2. Check Mode
	mode := os.Getenv("ROAST_MODE")
	if mode == "LOCAL" {
		roastWithLocal(diffContent)
	} else {
		roastWithGemini(diffContent)
	}
}

func roastWithLocal(diffContent string) {
	apiKey := os.Getenv("ROAST_API_KEY")
	if apiKey == "" {
		apiKey = "lm-studio" // Default for local
	}
	baseURL := os.Getenv("ROAST_LOCAL_URL")
	if baseURL == "" {
		baseURL = "http://localhost:1234/v1"
	}
	modelName := os.Getenv("ROAST_LOCAL_MODEL")
	if modelName == "" {
		modelName = "deepseek-r1-distill-qwen-7b"
	}
	showThinking := os.Getenv("SHOW_THINKING") == "true"

	config := openai.DefaultConfig(apiKey)
	config.BaseURL = baseURL
	client := openai.NewClientWithConfig(config)

	req := openai.ChatCompletionRequest{
		Model: modelName,
		Messages: []openai.ChatCompletionMessage{
			{
				Role:    openai.ChatMessageRoleSystem,
				Content: systemPrompt,
			},
			{
				Role:    openai.ChatMessageRoleUser,
				Content: diffContent,
			},
		},
		Stream: true,
	}

	stream, err := client.CreateChatCompletionStream(context.Background(), req)
	if err != nil {
		log.Fatalf("Local model error: %v", err)
	}
	defer stream.Close()

	var (
		inThinkBlock bool
		buffer       string
	)

	for {
		response, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			log.Fatalf("\nStream error: %v", err)
		}

		content := response.Choices[0].Delta.Content
		if showThinking {
			fmt.Print(content)
			continue
		}

		// Buffer logic to handle split tags
		buffer += content

		// Check for start tag
		if !inThinkBlock {
			if idx := strings.Index(buffer, "<think>"); idx != -1 {
				inThinkBlock = true
				// Print everything before <think>
				fmt.Print(buffer[:idx])
				buffer = buffer[idx+7:] // Advance past <think>
				fmt.Print("Thinking...")
			} else {
				// If we don't have a full tag yet, we need to be careful not to print partial tag
				// Simple heuristic: keep last 7 chars if they look like they could be start of <think>
				// For simplicity, let's just print if buffer doesn't contain partial start
				// But to be robust, let's just process.
				// Actually, simpler: just accumulate buffer until we are sure.
				// But we want streaming.
				// Let's assume tags come reasonably intact or we wait a bit.
				// Given the complexity of perfect streaming filter, let's do a simpler version:
				// If buffer gets too long without tag, print it.
				if len(buffer) > 20 && !strings.Contains(buffer, "<") {
					fmt.Print(buffer)
					buffer = ""
				}
			}
		}

		// Check for end tag
		if inThinkBlock {
			if idx := strings.Index(buffer, "</think>"); idx != -1 {
				inThinkBlock = false
				// Clear "Thinking..." line using ANSI escape code (Clear Line + Carriage Return)
				fmt.Print("\r\033[2K")
				buffer = buffer[idx+8:] // Advance past </think>
				// Print remaining buffer
				fmt.Print(buffer)
				buffer = ""
			} else {
				// We are thinking. Just consume buffer.
				// Print a dot to show activity
				fmt.Print(".")

				// Keep buffer small to avoid memory issues
				if len(buffer) > 20 {
					// Keep last 10 chars for partial tag match
					buffer = buffer[len(buffer)-10:]
				}
			}
		}
	}

	// Print any remaining buffer
	if !inThinkBlock && buffer != "" && !showThinking {
		fmt.Print(buffer)
	}

	fmt.Println("\n\n🔥 Roast Complete (Local).")
}

func roastWithGemini(diffContent string) {
	// 1. Security Check: Read Key from Env
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		log.Fatal("💀 Fatal: GEMINI_API_KEY is missing. Export it or die.")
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
	model.SystemInstruction = genai.NewUserContent(genai.Text(systemPrompt))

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
