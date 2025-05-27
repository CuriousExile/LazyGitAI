package config

type LLMOptions map[string]string

type LLMConfig struct {
	Type         string     `yaml:"type"`
	LLMOptions   LLMOptions `yaml:"llmOptions"`
	CommitPrompt string     `yaml:"commitPrompt"`
}

type OllamaOptions struct {
	URL   string
	Model string
}
