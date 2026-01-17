package policy

import "time"

type Action string

const (
	ActionAllow Action = "allow"
	ActionWarn  Action = "warn"
	// ActionBlock  Action = "block"
)

type ContentRule struct {
	Keywords []string `yaml:"keywords"`
	Action   Action   `yaml:"action"`
}

type DomainRules struct {
	Domain              string        `yaml:"domain"`
	Action              Action        `yaml:"action"`
	ContentRules        []ContentRule `yaml:"content_rules"`
	DailyLimit          time.Duration `yaml:"daily_limit"`
	LimitExceededAction Action        `yaml:"limit_exceeded_action"`
}

type PolicyMode struct {
	DefaultAction Action        `yaml:"default_action"`
	Domains       []DomainRules `yaml:"domains"`
}

type Policy struct {
	Modes map[string]PolicyMode `yaml:"modes"`
}

type PolicyEvaluator interface {
	parsePolicy(file string)
}
