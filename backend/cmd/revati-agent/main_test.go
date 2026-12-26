// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func setEnv(t *testing.T, kv map[string]string) {
	t.Helper()
	for _, k := range []string{"AGENT_LISTEN", "AGENT_UPSTREAM", "AGENT_API_KEY", "AGENT_API_KEY_FILE", "AGENT_LOCAL_TOKEN", "AGENT_LOCAL_TOKEN_FILE",
		"AGENT_SPOOL_DIR", "AGENT_MAX_EVENTS", "AGENT_MAX_BYTES", "AGENT_MAX_AGE", "AGENT_WORKERS", "AGENT_FORWARD_TIMEOUT", "AGENT_TLS_INSECURE"} {
		t.Setenv(k, "")
	}
	for k, v := range kv {
		t.Setenv(k, v)
	}
}

func TestDefaultsAreSafeAndSane(t *testing.T) {
	setEnv(t, map[string]string{"AGENT_UPSTREAM": "https://revati.example", "AGENT_API_KEY": "zrk_x"})
	listen, dir, cfg, err := loadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if listen != "127.0.0.1:8085" || dir != "./revati-agent-spool" {
		t.Fatalf("listen=%s dir=%s: the default must be loopback-only", listen, dir)
	}
	if cfg.Limits.MaxEvents != 100000 || cfg.Limits.MaxBytes != 256<<20 || cfg.MaxAge != 72*time.Hour || cfg.Workers != 4 || cfg.TLSInsecure {
		t.Fatalf("%+v", cfg)
	}
}

func TestAnUpstreamIsRequiredAndMustBeAWebURL(t *testing.T) {
	for _, up := range []string{"", "revati.example", "ftp://revati", "http://", "://x"} {
		setEnv(t, map[string]string{"AGENT_UPSTREAM": up})
		if _, _, _, err := loadConfig(); err == nil {
			t.Errorf("upstream %q should be refused", up)
		}
	}
}

func TestListeningOnTheNetworkRequiresALocalToken(t *testing.T) {
	for addr, loop := range map[string]bool{"127.0.0.1:8085": true, "[::1]:8085": true, "localhost:8085": true, "0.0.0.0:8085": false, ":8085": false, "192.168.1.5:8085": false} {
		setEnv(t, map[string]string{"AGENT_UPSTREAM": "http://r", "AGENT_LISTEN": addr})
		_, _, _, err := loadConfig()
		if loop && err != nil {
			t.Errorf("%s is loopback and needs no token: %v", addr, err)
		}
		if !loop && (err == nil || !strings.Contains(err.Error(), "AGENT_LOCAL_TOKEN")) {
			t.Errorf("%s is reachable from the network and must demand a token: %v", addr, err)
		}
		setEnv(t, map[string]string{"AGENT_UPSTREAM": "http://r", "AGENT_LISTEN": addr, "AGENT_LOCAL_TOKEN": "tok"})
		if _, _, _, err := loadConfig(); err != nil {
			t.Errorf("%s with a token: %v", addr, err)
		}
	}
}

func TestSecretsCanComeFromFiles(t *testing.T) {
	dir := t.TempDir()
	key := filepath.Join(dir, "key")
	_ = os.WriteFile(key, []byte("zrk_from_file\n"), 0o600)
	setEnv(t, map[string]string{"AGENT_UPSTREAM": "http://r", "AGENT_API_KEY_FILE": key})
	_, _, cfg, err := loadConfig()
	if err != nil || cfg.APIKey != "zrk_from_file" {
		t.Fatalf("key=%q err=%v (surrounding whitespace must be trimmed)", cfg.APIKey, err)
	}
	setEnv(t, map[string]string{"AGENT_UPSTREAM": "http://r", "AGENT_API_KEY_FILE": filepath.Join(dir, "missing")})
	if _, _, _, err := loadConfig(); err == nil || !strings.Contains(err.Error(), "AGENT_API_KEY_FILE") {
		t.Fatalf("an unreadable secret file must stop the agent, not run it without credentials: %v", err)
	}
}

func TestNumbersAndDurationsAreValidated(t *testing.T) {
	for name, kv := range map[string]map[string]string{
		"events":  {"AGENT_MAX_EVENTS": "many"},
		"bytes":   {"AGENT_MAX_BYTES": "-1"},
		"workers": {"AGENT_WORKERS": "x"},
		"age":     {"AGENT_MAX_AGE": "three days"},
		"timeout": {"AGENT_FORWARD_TIMEOUT": "0s"},
	} {
		kv["AGENT_UPSTREAM"] = "http://r"
		setEnv(t, kv)
		if _, _, _, err := loadConfig(); err == nil {
			t.Errorf("%s: a bad value must be an error, not silently the default", name)
		}
	}
	setEnv(t, map[string]string{"AGENT_UPSTREAM": "http://r", "AGENT_MAX_AGE": "0", "AGENT_FORWARD_TIMEOUT": "2s", "AGENT_TLS_INSECURE": "TRUE"})
	_, _, cfg, err := loadConfig()
	if err != nil || cfg.MaxAge != 0 || cfg.ForwardTimout != 2*time.Second || !cfg.TLSInsecure {
		t.Fatalf("%+v %v", cfg, err)
	}
}
