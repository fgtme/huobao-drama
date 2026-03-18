package ai

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type ClaudeClient struct {
	BaseURL    string
	APIKey     string
	Model      string
	Endpoint   string
	Version    string
	HTTPClient *http.Client
}

// Claude Messages API 请求结构
type ClaudeRequest struct {
	Model     string           `json:"model"`
	MaxTokens int              `json:"max_tokens"`
	System    string           `json:"system,omitempty"`
	Messages  []ClaudeMessage  `json:"messages"`
	Temperature *float64       `json:"temperature,omitempty"`
	TopP        *float64       `json:"top_p,omitempty"`
}

type ClaudeMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// Claude Messages API 响应结构
type ClaudeResponse struct {
	ID           string               `json:"id"`
	Type         string               `json:"type"`
	Role         string               `json:"role"`
	Content      []ClaudeContentBlock `json:"content"`
	Model        string               `json:"model"`
	StopReason   string               `json:"stop_reason"`
	StopSequence *string              `json:"stop_sequence"`
	Usage        struct {
		InputTokens  int `json:"input_tokens"`
		OutputTokens int `json:"output_tokens"`
	} `json:"usage"`
}

type ClaudeContentBlock struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type ClaudeErrorResponse struct {
	Type  string `json:"type"`
	Error struct {
		Type    string `json:"type"`
		Message string `json:"message"`
	} `json:"error"`
}

func NewClaudeClient(baseURL, apiKey, model, endpoint string) *ClaudeClient {
	if baseURL == "" {
		baseURL = "https://api.anthropic.com"
	}
	if endpoint == "" {
		endpoint = "/v1/messages"
	}
	if model == "" {
		model = "claude-sonnet-4-6"
	}
	return &ClaudeClient{
		BaseURL:  baseURL,
		APIKey:   apiKey,
		Model:    model,
		Endpoint: endpoint,
		Version:  "2023-06-01",
		HTTPClient: &http.Client{
			Timeout: 10 * time.Minute,
		},
	}
}

func (c *ClaudeClient) GenerateText(prompt string, systemPrompt string, options ...func(*ChatCompletionRequest)) (string, error) {
	// 从 options 中提取参数（复用 ChatCompletionRequest 作为通用选项载体）
	optReq := &ChatCompletionRequest{}
	for _, opt := range options {
		opt(optReq)
	}

	req := ClaudeRequest{
		Model:    c.Model,
		MaxTokens: 8192,
		Messages: []ClaudeMessage{
			{Role: "user", Content: prompt},
		},
	}

	if systemPrompt != "" {
		req.System = systemPrompt
	}
	if optReq.MaxTokens != nil {
		req.MaxTokens = *optReq.MaxTokens
	}
	if optReq.MaxCompletionTokens != nil {
		req.MaxTokens = *optReq.MaxCompletionTokens
	}
	if optReq.Temperature != 0 {
		req.Temperature = &optReq.Temperature
	}
	if optReq.TopP != 0 {
		req.TopP = &optReq.TopP
	}

	jsonData, err := json.Marshal(req)
	if err != nil {
		fmt.Printf("Claude: Failed to marshal request: %v\n", err)
		return "", fmt.Errorf("marshal request: %w", err)
	}

	url := c.BaseURL + c.Endpoint
	safeURL := url
	fmt.Printf("Claude: Sending request to: %s\n", safeURL)
	requestPreview := string(jsonData)
	if len(jsonData) > 300 {
		requestPreview = string(jsonData[:300]) + "..."
	}
	fmt.Printf("Claude: Request body: %s\n", requestPreview)

	httpReq, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Printf("Claude: Failed to create request: %v\n", err)
		return "", fmt.Errorf("create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-api-key", c.APIKey)
	httpReq.Header.Set("anthropic-version", c.Version)

	fmt.Printf("Claude: Executing HTTP request...\n")
	resp, err := c.HTTPClient.Do(httpReq)
	if err != nil {
		fmt.Printf("Claude: HTTP request failed: %v\n", err)
		return "", fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	fmt.Printf("Claude: Received response with status: %d\n", resp.StatusCode)

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("Claude: Failed to read response body: %v\n", err)
		return "", fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		fmt.Printf("Claude: API error (status %d): %s\n", resp.StatusCode, string(body))
		var errResp ClaudeErrorResponse
		if jsonErr := json.Unmarshal(body, &errResp); jsonErr == nil && errResp.Error.Message != "" {
			return "", fmt.Errorf("API error: %s", errResp.Error.Message)
		}
		return "", fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
	}

	bodyPreview := string(body)
	if len(body) > 500 {
		bodyPreview = string(body[:500]) + "..."
	}
	fmt.Printf("Claude: Response body: %s\n", bodyPreview)

	var result ClaudeResponse
	if err := json.Unmarshal(body, &result); err != nil {
		errorPreview := string(body)
		if len(body) > 200 {
			errorPreview = string(body[:200])
		}
		fmt.Printf("Claude: Failed to parse response: %v\n", err)
		return "", fmt.Errorf("parse response: %w, body preview: %s", err, errorPreview)
	}

	fmt.Printf("Claude: Successfully parsed response, content blocks: %d\n", len(result.Content))

	if len(result.Content) == 0 {
		fmt.Printf("Claude: No content in response\n")
		return "", fmt.Errorf("no content in response")
	}

	// 找到第一个 text 类型的内容块
	for _, block := range result.Content {
		if block.Type == "text" {
			fmt.Printf("Claude: Generated text length: %d\n", len(block.Text))
			return block.Text, nil
		}
	}

	return "", fmt.Errorf("no text content in response")
}

func (c *ClaudeClient) GenerateImage(prompt string, size string, n int) ([]string, error) {
	return nil, fmt.Errorf("GenerateImage not implemented for Claude client")
}

func (c *ClaudeClient) TestConnection() error {
	fmt.Printf("Claude: TestConnection called with BaseURL=%s, Model=%s, Endpoint=%s\n", c.BaseURL, c.Model, c.Endpoint)
	_, err := c.GenerateText("Hello", "", WithMaxTokens(50))
	if err != nil {
		fmt.Printf("Claude: TestConnection failed: %v\n", err)
	} else {
		fmt.Printf("Claude: TestConnection succeeded\n")
	}
	return err
}
