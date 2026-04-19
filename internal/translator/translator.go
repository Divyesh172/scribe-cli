package translator

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

type OllamaRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	System string `json:"system"`
	Stream bool   `json:"stream"`
}

type OllamaResponse struct {
	Response string `json:"response"`
}

// TranslateText handles the communication with your local Ollama instance.
func TranslateText(rawText string) (string, error) {
	// 1. Chunking: Split by double newlines to preserve paragraph integrity.
	paragraphs := strings.Split(rawText, "\n\n")
	var translatedChapters []string

	systemPrompt := `You are an elite webnovel translator. 
	    CRITICAL INSTRUCTION: Do NOT leave any Chinese characters in the output. 
	    Every single character must be translated into English.
	    
	    GLOSSARY & STYLE:
	    - 阵法 (Zhènfǎ) -> Array Formation
	    - 墨画 (Mò Huà) -> Ink Painting (The MC's name)
	    - 卯时 (Mǎo shí) -> The Mao Hour (5-7 AM)
	    - 天道 (Tiāndào) -> Heavenly Dao
	    - 入门 (Rùmén) -> Entry-level / Sect Entrance
	    - 灵石 (Língshí) -> Spirit Stones
	    
	    Translate for readability and flow. Use gritty, immersive English.`

	for i, para := range paragraphs {
		if strings.TrimSpace(para) == "" {
			continue
		}

		fmt.Printf("Translating chunk %d/%d...\n", i+1, len(paragraphs))

		reqPayload := OllamaRequest{
			Model:  "qwen2.5:7b-instruct-q4_K_M", // Ensure this matches your 'ollama list'
			Prompt: para,
			System: systemPrompt,
			Stream: false,
		}

		jsonData, _ := json.Marshal(reqPayload)
		resp, err := http.Post("http://localhost:11434/api/generate", "application/json", bytes.NewBuffer(jsonData))
		if err != nil {
			return "", fmt.Errorf("ollama connection failed: %w", err)
		}

		var ollamaResp OllamaResponse
		json.NewDecoder(resp.Body).Decode(&ollamaResp)
		resp.Body.Close()

		translatedChapters = append(translatedChapters, ollamaResp.Response)
	}

	return strings.Join(translatedChapters, "\n\n"), nil
}
