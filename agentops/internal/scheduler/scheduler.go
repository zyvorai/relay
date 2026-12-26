// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package scheduler

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"time"

	"github.com/zyvorai/zyvor-revati/agentops/internal/agent"
)

type Job struct {
	Name            string `json:"name"`
	Prompt          string `json:"prompt"`
	IntervalSeconds int    `json:"interval_seconds"`
	Enabled         bool   `json:"enabled"`
}

type File struct {
	Jobs []Job `json:"jobs"`
}

type Scheduler struct {
	Agent *agent.Engine
	Jobs  []Job
}

func Load(path string) ([]Job, error) {
	if path == "" {
		return nil, nil
	}
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var f File
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, err
	}
	return f.Jobs, nil
}

func (s *Scheduler) Start(ctx context.Context) {
	for _, job := range s.Jobs {
		job := job
		if !job.Enabled || job.IntervalSeconds < 60 || job.Prompt == "" {
			continue
		}
		go func() {
			t := time.NewTicker(time.Duration(job.IntervalSeconds) * time.Second)
			defer t.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-t.C:
					runCtx, cancel := context.WithTimeout(ctx, 5*time.Minute)
					res, err := s.Agent.Run(runCtx, job.Prompt, agent.RunOptions{Toolsets: agent.DefaultToolsets()})
					cancel()
					if err != nil {
						log.Printf("scheduled job=%q error=%v", job.Name, err)
						continue
					}
					log.Printf("scheduled job=%q result=%q", job.Name, res.Final)
				}
			}
		}()
	}
}
