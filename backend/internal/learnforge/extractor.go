package learnforge

import (
	"fmt"
	"log"
	"os/exec"
	"strings"
)

// extractTextWithMarkItDown uses Microsoft's MarkItDown CLI to extract
// text from PDF, DOCX, PPTX, Excel, HTML files as Markdown.
// Falls back to empty string if markitdown is not installed.
func extractTextWithMarkItDown(filePath string) (string, error) {
	cmd := exec.Command("markitdown", filePath)
	output, err := cmd.Output()
	if err != nil {
		// Check if markitdown is not installed
		if _, lookErr := exec.LookPath("markitdown"); lookErr != nil {
			log.Printf("markitdown not installed, skipping text extraction")
			return "", fmt.Errorf("markitdown not installed: %w", lookErr)
		}
		return "", fmt.Errorf("markitdown failed: %w", err)
	}

	text := strings.TrimSpace(string(output))
	if len(text) == 0 {
		return "", fmt.Errorf("markitdown returned empty text (possibly scanned/image PDF)")
	}

	log.Printf("MarkItDown extracted %d chars from %s", len(text), filePath)
	return text, nil
}

// chunkText splits a long text into chunks of approximately maxChars each,
// breaking at paragraph boundaries when possible.
func chunkText(text string, maxChars int) []string {
	if len(text) <= maxChars {
		return []string{text}
	}

	var chunks []string
	paragraphs := strings.Split(text, "\n\n")
	current := ""

	for _, p := range paragraphs {
		if len(current)+len(p)+2 > maxChars && len(current) > 0 {
			chunks = append(chunks, strings.TrimSpace(current))
			current = p
		} else {
			if current != "" {
				current += "\n\n"
			}
			current += p
		}
	}
	if len(current) > 0 {
		chunks = append(chunks, strings.TrimSpace(current))
	}

	return chunks
}
