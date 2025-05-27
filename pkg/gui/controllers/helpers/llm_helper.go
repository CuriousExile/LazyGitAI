package helpers

import "github.com/jesseduffield/lazygit/pkg/llm"

type LLMHelper struct {
	c  *HelperCommon
	AI llm.LLMClient
}

func NewLLMHelper(c *HelperCommon) *LLMHelper {
	var ai llm.LLMClient
	switch c.Common.UserConfig().LLMConfig.Type {
	case "ollama":
		ai = llm.NewOllama(&c.Common.UserConfig().LLMConfig)
	default:
		ai = llm.NewOllama(&c.Common.UserConfig().LLMConfig)
	}
	return &LLMHelper{
		c:  c,
		AI: ai,
	}
}
