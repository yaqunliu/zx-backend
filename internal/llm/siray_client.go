package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	defaultTimeout         = 5 * time.Minute
	defaultMaxOutput       = 128000
	defaultGeminiMaxOutput = 65536
)

type SirayClient struct {
	apiKey     string
	modelID    string
	httpClient *http.Client
}

func NewSirayClient(apiKey, modelID string) (*SirayClient, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("API key is required")
	}
	if modelID == "" {
		return nil, fmt.Errorf("model ID is required")
	}
	return &SirayClient{
		apiKey:  apiKey,
		modelID: modelID,
		httpClient: &http.Client{
			Timeout: defaultTimeout,
		},
	}, nil
}

func (c *SirayClient) isChatCompletionsModel() bool {
	return c.modelID != "openai/gpt-5.2"
}

// doResponsesRequest 执行 Responses API 请求（用于 openai/gpt-5.2）
func (c *SirayClient) doResponsesRequest(ctx context.Context, reqBody ResponsesRequest) (*ResponsesResponse, error) {
	payload, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", "https://api.siray.ai/v1/responses", bytes.NewBuffer(payload))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
	}

	var result ResponsesResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("parse response: %w", err)
	}

	return &result, nil
}

// doChatCompletionsRequest 执行 Chat Completions API 请求（用于 google/gemini）
func (c *SirayClient) doChatCompletionsRequest(ctx context.Context, reqBody ChatCompletionsRequest) (*ChatCompletionsResponse, error) {
	payload, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", "https://api.siray.ai/v1/chat/completions", bytes.NewBuffer(payload))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
	}

	var result ChatCompletionsResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("parse response: %w", err)
	}

	return &result, nil
}

// 从 output items 里提取所有 output_text
func extractOutputText(r ResponsesResponse) string {
	var b strings.Builder
	for _, item := range r.Output {
		if item.Type != "message" {
			continue
		}
		// 只取 assistant 的输出更安全
		if item.Role != "" && item.Role != "assistant" {
			continue
		}
		for _, part := range item.Content {
			if part.Type == "output_text" && part.Text != "" {
				if b.Len() > 0 {
					b.WriteString("\n")
				}
				b.WriteString(part.Text)
			}
		}
	}
	return b.String()
}

// 从 Chat Completions 响应中提取文本
func extractChatCompletionsText(r ChatCompletionsResponse) string {
	if len(r.Choices) == 0 {
		return ""
	}
	return r.Choices[0].Message.Content
}

// CallLLM 使用 Responses API：支持 reasoning.effort
func (c *SirayClient) CallLLM(ctx context.Context, systemPrompt, userPrompt string) (string, error) {
	// 根据模型选择不同的 API 格式
	if c.isChatCompletionsModel() {
		reqBody := ChatCompletionsRequest{
			Model: c.modelID,
			Messages: []Message{
				{Role: "system", Content: systemPrompt},
				{Role: "user", Content: userPrompt},
			},
			MaxTokens: defaultGeminiMaxOutput,
			Stream:    false,
		}

		result, err := c.doChatCompletionsRequest(ctx, reqBody)
		if err != nil {
			return "", err
		}

		text := extractChatCompletionsText(*result)
		if strings.TrimSpace(text) == "" {
			return "", fmt.Errorf("no response text from LLM")
		}
		return text, nil
	}

	// 使用 Responses API（GPT-5.2）
	// 你要"深入思考"就把 effort 提高：medium/high/xhigh
	// 同时：不要传 temperature/top_p（避免 gpt-5.2 在高 effort 下报参数不兼容）
	reqBody := ResponsesRequest{
		Model:           c.modelID,
		Instructions:    systemPrompt,
		Input:           userPrompt, // 最简单：直接用 string input
		MaxOutputTokens: defaultMaxOutput,
		Reasoning: &ReasoningCfg{
			Effort: "medium",
		},
		Text: &TextCfg{
			Verbosity: "medium",
		},
		Stream: false,
	}

	result, err := c.doResponsesRequest(ctx, reqBody)
	if err != nil {
		return "", err
	}

	text := extractOutputText(*result)
	if strings.TrimSpace(text) == "" {
		return "", fmt.Errorf("no response text from LLM")
	}
	return text, nil
}

// CallGPT4o 调用 gpt-4o（用于简单任务，无需推理）
func (c *SirayClient) CallGPT4o(ctx context.Context, systemPrompt, userPrompt string) (string, error) {
	reqBody := ResponsesRequest{
		Model:           "openai/gpt-4o",
		Instructions:    systemPrompt,
		Input:           userPrompt,
		MaxOutputTokens: 1000,
		Stream:          false,
	}

	result, err := c.doResponsesRequest(ctx, reqBody)
	if err != nil {
		return "", err
	}

	text := extractOutputText(*result)
	if strings.TrimSpace(text) == "" {
		return "", fmt.Errorf("no response text from LLM")
	}
	return text, nil
}

// CallGPT5WithContext 调用 gpt-5.2 并支持 previous_response_id（多轮对话）
func (c *SirayClient) CallGPT5WithContext(ctx context.Context, systemPrompt, userPrompt, previousResponseID string) (content string, responseID string, err error) {
	reqBody := ResponsesRequest{
		Model:           "openai/gpt-5.2",
		Instructions:    systemPrompt,
		Input:           userPrompt,
		MaxOutputTokens: defaultMaxOutput,
		Reasoning: &ReasoningCfg{
			Effort: "high", // 问答需要深度思考
		},
		Text: &TextCfg{
			Verbosity: "medium",
		},
		Stream: false,
	}

	// 如果有 previous_response_id，添加到请求体以支持多轮对话
	if previousResponseID != "" {
		reqBody.PreviousResponseID = previousResponseID
	}

	result, err := c.doResponsesRequest(ctx, reqBody)
	if err != nil {
		return "", "", err
	}

	text := extractOutputText(*result)
	if strings.TrimSpace(text) == "" {
		return "", "", fmt.Errorf("no response text from LLM")
	}

	return text, result.ID, nil
}
