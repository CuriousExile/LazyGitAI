package llm

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/jesseduffield/lazygit/pkg/config"
)

type Ollama struct {
	config *config.LLMConfig
	client *http.Client
}

func NewOllama(config *config.LLMConfig) *Ollama {
	return &Ollama{
		config: config,
		client: &http.Client{},
	}
}

func (self *Ollama) HandleMessage(diff string, config config.LLMConfig) Response {
	request := self.buildRequest(diff)
	resp, err := self.sendToOllama(request)
	if err != nil {
		return Response{
			Messages: []string{err.Error()},
		}
	}
	return Response{
		Messages: SplitMessageIntoLines(resp.Message),
	}
}

func SplitMessageIntoLines(msg OllamaMessage) []string {
	lines := strings.Split(msg.Content, "\n")

	var nonEmptyLines []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			nonEmptyLines = append(nonEmptyLines, line)
		}
	}
	if len(nonEmptyLines) > 5 {
		return nonEmptyLines[:5]
	}
	return nonEmptyLines
}

func (self *Ollama) buildPrompt(diff string) string {
	prompt := self.config.CommitPrompt + diff
	return prompt
}

func (self *Ollama) buildRequest(diff string) OllamaRequest {
	msg := OllamaMessage{
		Role:    "user",
		Content: self.buildPrompt(diff),
	}
	req := OllamaRequest{
		Model:    self.config.LLMOptions["model"],
		Stream:   false,
		Messages: []OllamaMessage{msg},
	}
	return req
}

func (self *Ollama) sendToOllama(ollamaReq OllamaRequest) (*OllamaResponse, error) {
	url := self.config.LLMOptions["url"]
	js, err := json.Marshal(&ollamaReq)
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(js))
	if err != nil {
		return nil, err
	}
	httpResp, err := self.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer httpResp.Body.Close()

	ollamaResp := OllamaResponse{}
	err = json.NewDecoder(httpResp.Body).Decode(&ollamaResp)
	if err != nil {
		ollamaResp.Model = err.Error()
	}
	// bodyBytes, err := io.ReadAll(httpResp.Body)
	// ollamaResp.Model = string(bodyBytes)
	return &ollamaResp, err
}

type OllamaRequest struct {
	Model    string          `json:"model"`
	Messages []OllamaMessage `json:"messages"`
	Stream   bool            `json:"stream"`
}

type OllamaMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type OllamaResponse struct {
	Model              string        `json:"model"`
	CreatedAt          time.Time     `json:"created_at"`
	Message            OllamaMessage `json:"message"`
	Done               bool          `json:"done"`
	TotalDuration      int64         `json:"total_duration"`
	LoadDuration       int           `json:"load_duration"`
	PromptEvalCount    int           `json:"prompt_eval_count"`
	PromptEvalDuration int           `json:"prompt_eval_duration"`
	EvalCount          int           `json:"eval_count"`
	EvalDuration       int64         `json:"eval_duration"`
}
