package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"slices"
	"time"
)

var documentTypeEnum = []string{
	"work_order",
	"contract",
	"issue_note",
	"Unknown",
}

type aiRes struct {
	EntityType string `json:"entity_type"`
}

func AnalyzeDocument(text string) string {
	apiKey := os.Getenv("OPENAI_API_KEY")
	url := os.Getenv("OPENAI_BASE_URL")
	model := os.Getenv("OPENAI_MODEL")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	reqBody := map[string]interface{}{
		"model": model,
		"messages": []map[string]string{
			{
				"role":    "system",
				"content": `ตอนนี้คุณต้องเป็นคนที่ประเมินประเภทเอกสาร ตอบเป็น JSON {"entity_type": "..."} เท่านั่น และเลือกได้แค่ work_order, contract, issue_note, Unknown ห้ามอธิบายเพิ่มเติม`,
			},
			{
				"role":    "user",
				"content": text,
			},
		},
		"response_format": map[string]string{
			"type": "json_object",
		},
		"temperature": 0.0,
	}

	jsonBody, _ := json.Marshal(reqBody)

	req, _ := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonBody))
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-type", "application/json")

	client := http.Client{}
	resp, err := client.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		return "Unknown"
	}
	defer resp.Body.Close()

	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}

	json.NewDecoder(resp.Body).Decode(&result)

	var aiRes aiRes
	json.Unmarshal([]byte(result.Choices[0].Message.Content), &aiRes)

	if aiRes.EntityType == "" {
		return "Unknown"
	}

	if !slices.Contains(documentTypeEnum, aiRes.EntityType) {
		return "Unknown"
	}

	return aiRes.EntityType

}
