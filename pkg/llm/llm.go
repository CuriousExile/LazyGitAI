package llm

import "github.com/jesseduffield/lazygit/pkg/config"

type LLMClient interface {
	HandleMessage(diff string, config config.LLMConfig) Response
}

type Response struct {
	Messages []string
}
