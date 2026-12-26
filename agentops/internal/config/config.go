// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	ListenAddr          string
	StatePath           string
	DomainPackPath      string
	SkillsDir           string
	ConnectorsPath      string
	SchedulesPath       string
	LLMBaseURL          string
	LLMAPIKey           string
	LLMModel            string
	LLMTimeout          time.Duration
	MaxAgentTurns       int
	MaxDelegateChildren int
	AutoAnalyze         bool
	AutonomyLevel       int
	AllowedWebhookHosts []string
	APIToken            string // when set, /v1/* requires Authorization: Bearer <token>
}

func Load() Config {
	return Config{
		ListenAddr:          env("LISTEN_ADDR", ":8080"),
		StatePath:           env("STATE_PATH", "/data/state.json"),
		DomainPackPath:      env("DOMAIN_PACK", "/app/domain-packs/generic.json"),
		SkillsDir:           env("SKILLS_DIR", "/app/skills"),
		ConnectorsPath:      env("CONNECTORS_PATH", "/app/configs/connectors.json"),
		SchedulesPath:       env("SCHEDULES_PATH", "/app/configs/schedules.json"),
		LLMBaseURL:          strings.TrimRight(env("LLM_BASE_URL", ""), "/"),
		LLMAPIKey:           os.Getenv("LLM_API_KEY"),
		LLMModel:            env("LLM_MODEL", "gpt-4.1-mini"),
		LLMTimeout:          time.Duration(envInt("LLM_TIMEOUT_SECONDS", 60)) * time.Second,
		MaxAgentTurns:       envInt("MAX_AGENT_TURNS", 12),
		MaxDelegateChildren: envInt("MAX_DELEGATE_CHILDREN", 3),
		AutoAnalyze:         envBool("AUTO_ANALYZE", false),
		AutonomyLevel:       envInt("AUTONOMY_LEVEL", 1),
		AllowedWebhookHosts: splitCSV(os.Getenv("ALLOWED_WEBHOOK_HOSTS")),
		APIToken:            os.Getenv("API_TOKEN"),
	}
}
func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
func envInt(k string, d int) int {
	v, err := strconv.Atoi(os.Getenv(k))
	if err == nil {
		return v
	}
	return d
}
func envBool(k string, d bool) bool {
	v := strings.ToLower(os.Getenv(k))
	if v == "1" || v == "true" || v == "yes" {
		return true
	}
	if v == "0" || v == "false" || v == "no" {
		return false
	}
	return d
}
func splitCSV(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	p := strings.Split(s, ",")
	out := make([]string, 0, len(p))
	for _, x := range p {
		x = strings.TrimSpace(x)
		if x != "" {
			out = append(out, x)
		}
	}
	return out
}
