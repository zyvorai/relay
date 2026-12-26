// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package metrics

import (
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	AcceptTotal = promauto.NewCounter(prometheus.CounterOpts{
		Name: "revati_accept_total",
		Help: "Events accepted (new, not duplicates)",
	})
	AcceptDuplicateTotal = promauto.NewCounter(prometheus.CounterOpts{
		Name: "revati_accept_duplicate_total",
		Help: "Duplicate accepts suppressed",
	})
	AcceptLatency = promauto.NewHistogram(prometheus.HistogramOpts{
		Name:    "revati_accept_latency_seconds",
		Help:    "AcceptEvent latency",
		Buckets: prometheus.DefBuckets,
	})
	JobProcessed = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "revati_job_processed_total",
		Help: "Jobs processed by kind and result",
	}, []string{"kind", "result"})
	NotifyFailures = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "revati_notify_failures_total",
		Help: "Notification send failures by channel",
	}, []string{"channel"})
	OutboxPublishFailures = promauto.NewCounter(prometheus.CounterOpts{
		Name: "revati_outbox_publish_failures_total",
		Help: "Outbox publish failures",
	})
	OutboxPublished = promauto.NewCounter(prometheus.CounterOpts{
		Name: "revati_outbox_published_total",
		Help: "Outbox messages successfully published",
	})
	StageTransitions = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "revati_stage_transitions_total",
		Help: "Event state transitions observed via audit/workflow",
	}, []string{"state"})
	EventsAcceptedGauge = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "revati_events_accepted",
		Help: "Dashboard: accepted events",
	})
	EventsActiveGauge = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "revati_events_active",
		Help: "Dashboard: active events",
	})
	AwaitingAckGauge = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "revati_events_awaiting_ack",
		Help: "Dashboard: awaiting ack",
	})
	EscalatedGauge = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "revati_events_escalated",
		Help: "Dashboard: escalated",
	})
	VerifiedGauge = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "revati_actions_verified",
		Help: "Dashboard: verified actions",
	})
	DuplicatesGauge = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "revati_duplicates_suppressed",
		Help: "Dashboard: duplicates suppressed",
	})
	DLQGauge = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "revati_dlq_jobs",
		Help: "Dashboard: DLQ jobs",
	})
	OutboxPendingGauge = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "revati_outbox_pending",
		Help: "Pending outbox messages (approximate lag signal)",
	})
	JobsPendingByKind = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "revati_jobs_pending",
		Help: "Pending/retry/leased jobs by kind (backpressure signal)",
	}, []string{"kind"})
	NotifySuccessPercent = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "revati_notification_provider_success_percent",
		Help: "Dashboard: notification success percent",
	})
	AckRatePercent = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "revati_ack_rate_percent",
		Help: "Dashboard: ack rate percent",
	})
)

func Handler() http.Handler { return promhttp.Handler() }

func ObserveAccept(d time.Duration, created bool) {
	AcceptLatency.Observe(d.Seconds())
	if created {
		AcceptTotal.Inc()
	} else {
		AcceptDuplicateTotal.Inc()
	}
}
