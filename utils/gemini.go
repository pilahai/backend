package utils

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

func ClassifyImageWithGemini(imageBytes []byte) (json.RawMessage, error) {
	ctx := context.Background()

	client, err := genai.NewClient(ctx, option.WithAPIKey(os.Getenv("GEMINI_API_KEY")))
	if err != nil {
		return nil, fmt.Errorf("failed to create client: %w", err)
	}
	defer client.Close()

	model := client.GenerativeModel("gemini-2.0-flash")

	prompt := `
Classify this waste image as organic or inorganic.
Return ONLY valid JSON (no explanation, no markdown).
Schema:
[
	{
		"id": "string",
		"label": "organic|inorganic",
		"confidence": float,
		"title": "string",
		"box_2d": [x_min, y_min, x_max, y_max]
	},
	...
]`

	resp, err := model.GenerateContent(ctx,
		genai.ImageData("image/jpeg", imageBytes),
		genai.Text(prompt),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to generate content: %w", err)
	}

	if len(resp.Candidates) == 0 ||
		resp.Candidates[0].Content == nil ||
		len(resp.Candidates[0].Content.Parts) == 0 {
		return nil, fmt.Errorf("no valid response from Gemini")
	}

	text, ok := resp.Candidates[0].Content.Parts[0].(genai.Text)
	if !ok {
		return nil, fmt.Errorf("unexpected response type from Gemini")
	}

	// Bersihin output dari Gemini (hapus ```json ... ``` jika ada)
	clean := strings.TrimSpace(string(text))
	clean = strings.TrimPrefix(clean, "```json")
	clean = strings.TrimPrefix(clean, "```")
	clean = strings.TrimSuffix(clean, "```")
	clean = strings.TrimSpace(clean)

	// pastikan JSON valid
	var js json.RawMessage
	if err := json.Unmarshal([]byte(clean), &js); err != nil {
		return nil, fmt.Errorf("invalid JSON from Gemini: %w\nRaw: %s", err, clean)
	}

	return js, nil
}
