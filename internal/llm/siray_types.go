package llm

type ResponsesRequest struct {
	Model              string        `json:"model"`
	Instructions       string        `json:"instructions,omitempty"`         // system/developer prompt
	Input              any           `json:"input,omitempty"`                // string or array items
	MaxOutputTokens    int           `json:"max_output_tokens,omitempty"`    // replaces max_tokens
	PreviousResponseID string        `json:"previous_response_id,omitempty"` // 用于多轮对话
	Reasoning          *ReasoningCfg `json:"reasoning,omitempty"`
	Text               *TextCfg      `json:"text,omitempty"`
	Stream             bool          `json:"stream,omitempty"`
	Store              *bool         `json:"store,omitempty"`
	Temperature        *float64      `json:"temperature,omitempty"` // 注意：gpt-5.2 仅在 effort="none" 时可能允许
	TopP               *float64      `json:"top_p,omitempty"`       // 同上
}

type ReasoningCfg struct {
	Effort string `json:"effort,omitempty"` // none|low|medium|high|xhigh
}

type TextCfg struct {
	Verbosity string `json:"verbosity,omitempty"` // low|medium|high
}

type ResponsesResponse struct {
	ID     string       `json:"id"`
	Output []OutputItem `json:"output"`
	// 有些 SDK 有 output_text helper，但不同网关/兼容层未必直接给这个字段，所以别依赖它
}

type OutputItem struct {
	Type    string        `json:"type"`
	Role    string        `json:"role,omitempty"`
	Content []ContentPart `json:"content,omitempty"`
	// 其他类型（reasoning/tool calls）这里先不展开
}

type ContentPart struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
}

type ChatCompletionsRequest struct {
	Model     string    `json:"model"`
	Messages  []Message `json:"messages"`
	MaxTokens int       `json:"max_tokens,omitempty"`
	Stream    bool      `json:"stream,omitempty"`
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatCompletionsResponse struct {
	ID      string   `json:"id"`
	Model   string   `json:"model"`
	Object  string   `json:"object"`
	Created int64    `json:"created"`
	Choices []Choice `json:"choices"`
}

type Choice struct {
	Index        int     `json:"index"`
	Message      Message `json:"message"`
	FinishReason string  `json:"finish_reason"`
}
