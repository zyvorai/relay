// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/zyvorai/zyvor-revati/agentops/internal/agent"
	"github.com/zyvorai/zyvor-revati/agentops/internal/config"
	"github.com/zyvorai/zyvor-revati/agentops/internal/correlation"
	"github.com/zyvorai/zyvor-revati/agentops/internal/httpapi"
	"github.com/zyvorai/zyvor-revati/agentops/internal/llm"
	"github.com/zyvorai/zyvor-revati/agentops/internal/policy"
	"github.com/zyvorai/zyvor-revati/agentops/internal/scheduler"
	"github.com/zyvorai/zyvor-revati/agentops/internal/skills"
	"github.com/zyvorai/zyvor-revati/agentops/internal/state"
	"github.com/zyvorai/zyvor-revati/agentops/internal/tools"
)

func main() {
	cfg := config.Load()
	st, err := state.New(cfg.StatePath)
	if err != nil {
		log.Fatal(err)
	}
	pack, err := correlation.LoadPack(cfg.DomainPackPath)
	if err != nil {
		log.Fatalf("domain pack: %v", err)
	}
	sk := skills.New(cfg.SkillsDir)
	reg := tools.New(st, policy.Engine{AutonomyLevel: cfg.AutonomyLevel})
	tools.RegisterBuiltins(reg, st, sk, cfg.AllowedWebhookHosts)
	if err := tools.RegisterConnectors(reg, cfg.ConnectorsPath, cfg.AllowedWebhookHosts); err != nil {
		log.Fatalf("connectors: %v", err)
	}
	lc := llm.New(cfg.LLMBaseURL, cfg.LLMAPIKey, cfg.LLMModel, cfg.LLMTimeout)
	ag := &agent.Engine{LLM: lc, Registry: reg, Store: st, Skills: sk, MaxTurns: cfg.MaxAgentTurns, MaxDelegateChildren: cfg.MaxDelegateChildren}
	corr := &correlation.Engine{Pack: pack, Store: st}
	srv := &httpapi.Server{Store: st, Correlator: corr, Agent: ag, Registry: reg, AutoAnalyze: cfg.AutoAnalyze, APIToken: cfg.APIToken}
	if cfg.APIToken == "" {
		log.Printf("WARNING: API_TOKEN unset — /v1/* is unauthenticated (dev only)")
	}
	jobs, err := scheduler.Load(cfg.SchedulesPath)
	if err != nil {
		log.Fatalf("schedules: %v", err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	(&scheduler.Scheduler{Agent: ag, Jobs: jobs}).Start(ctx)

	httpSrv := &http.Server{Addr: cfg.ListenAddr, Handler: srv.Handler(), ReadHeaderTimeout: 5 * time.Second}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = httpSrv.Shutdown(shutdownCtx)
	}()
	log.Printf("agentops starting addr=%s domain_pack=%s llm=%v autonomy=L%d schedules=%d", cfg.ListenAddr, pack.Name, lc.Enabled(), cfg.AutonomyLevel, len(jobs))
	if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
