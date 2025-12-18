package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"github.com/openai/openai-go/v3/responses"
)

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		fmt.Println("Error loading .env file")
		os.Exit(1)
	}

	// Initialize OpenAI client once
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		fmt.Println("OPENAI_API_KEY not set in environment")
		os.Exit(1)
	}
	client := openai.NewClient(option.WithAPIKey(apiKey))

	name := ""
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Println("(g)enerate name, (v)erify name, or (q)uit")
		input, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Error reading input: ", err)
		}

		input = strings.TrimSpace(input)
		input = strings.ToLower(input)

		switch input {
		case "g", "generate":
			fmt.Println("Please enter prompt for name generator:")
			prompt, err := reader.ReadString('\n')
			if err != nil {
				fmt.Println("Error reading input: ", err)
				break
			}
			name, err = nameGenerator(client, strings.TrimSpace(prompt))
			if err != nil {
				fmt.Println(err)
				break
			}
			fmt.Println("Generated name:", name)

		case "v", "verify":
			if name == "" {
				fmt.Println("ERROR: target name has not been generated yet")
				break
			}
			fmt.Println("Please enter a candidate name:")
			candidateName, err := reader.ReadString('\n')
			if err != nil {
				fmt.Println("Error reading input: ", err)
				break
			}

			match, confidence, reason, err := verifyName(client, strings.TrimSpace(candidateName), name)
			if err != nil {
				fmt.Println(err)
			} else {
				if match {
					fmt.Println("Match")
				} else {
					fmt.Println("No Match")
				}
				fmt.Println("Confidence:", confidence)
				fmt.Println("Rationale:", reason)
			}
		case "q", "quit":
			return
		default:
			fmt.Println("Invalid input. Try again")
		}
		fmt.Println()
	}
}

func nameGenerator(client openai.Client, prompt string) (name string, err error) {
	fullPrompt := "Generate exactly one name based on the given prompt. Return only the name. No punctuation, no explanation. Prompt: " + prompt

	// Create context with 30 second timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	resp, err := client.Responses.New(ctx, responses.ResponseNewParams{
		Model:       "gpt-5-mini",
		Input:       responses.ResponseNewParamsInputUnion{OfString: openai.String(fullPrompt)},
	})

	if err != nil {
		return "", fmt.Errorf("error getting response from open ai: %w", err)
	}

	return resp.OutputText(), nil
}

type NameMatchResult struct {
	Match      bool   `json:"match"`
	Confidence int    `json:"confidence"`
	Rationale  string `json:"rationale"`
}

func verifyName(client openai.Client, candidateName string, lastNameGenerated string) (match bool, confidence int, reason string, err error) {
	prompt := fmt.Sprintf(`You are a name matching system. Your task is to determine whether two names refer to the same individual.
		Consider names a match if:
		- Minor misspelling or single-character edits that do NOT change the root of the name
		- Case differences
		- Universally equivalent nicknames with near-universal usage
		- Well-established phonetic or transliteration variants that preserve the same root (e.g., Steven and Stephen, Mohammed and Muhammad, Mc and Mac)

		Consider names not a match if:
		- The names are clearly different individuals
		- The name order changes
		- The surname root is different
		- A nickname relationship is plausible but NOT universally equivalent (e.g., Jack and John)
		- A surname differs by suffix, prefix, or inflection that could indicate lineage, geography, or family branch
		- The names are only superficially similar

		When evaluating nicknames:
		- Treat nicknames as equivalent ONLY if the nickname is:
			- Widely and default-assumed to refer to the formal name in isolation
			- Bidirectionally interchangeable without context
		- Do NOT infer nickname equivalence if the nickname can commonly exist as an independent given name
		- Do NOT infer nickname equivalence unless it is dominant across cultures and contexts

		## Output rules (STRICT)
		Return only valid JSON with the following fields:
		 - match: boolean
		 - confidence: integer from 1 - 100
		 - rationale: short explanation (1-2 sentences)
		 Include no additional text.

		 ## Names to Evaluate:
		 Target Name: %s
		 Candidate Name: %s
		 `, lastNameGenerated, candidateName)

	// Create context with 30 second timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	resp, err := client.Responses.New(ctx, responses.ResponseNewParams{
		Model:       "gpt-5-mini",
		Input:       responses.ResponseNewParamsInputUnion{OfString: openai.String(prompt)},
	})
	if err != nil {
		return false, -1, "", fmt.Errorf("error getting response from open ai: %w", err)
	}

	var result NameMatchResult
	if err = json.Unmarshal([]byte(resp.OutputText()), &result); err != nil {
		return false, -1, "", fmt.Errorf("error parsing response from open ai: %w", err)
	}

	return result.Match, result.Confidence, result.Rationale, nil
}
