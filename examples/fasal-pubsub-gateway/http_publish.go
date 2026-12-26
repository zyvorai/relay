// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package main

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"

	pubsubpb "cloud.google.com/go/pubsub/v2/apiv1/pubsubpb"
)

// httpPublish is a REST equivalent of the gRPC Publish call, matching Google's
// own REST publish shape, for clients/scripts that prefer curl over gRPC
// (this repo's existing smoke scripts, e.g. scripts/smoke.sh, are curl-based).
//
// Registered as "POST /v1/projects/{project}/topics/{topicVerb}" — Go's
// net/http.ServeMux wildcards must span a whole path segment, so the ":publish"
// verb suffix Google's REST API uses can't be its own wildcard and is split
// out here instead.
func (g *Gateway) httpPublish(w http.ResponseWriter, r *http.Request) {
	project := r.PathValue("project")
	topic, verb, ok := strings.Cut(r.PathValue("topicVerb"), ":")
	if !ok || verb != "publish" {
		http.NotFound(w, r)
		return
	}

	var in struct {
		Messages []struct {
			Data        string            `json:"data"`
			Attributes  map[string]string `json:"attributes"`
			OrderingKey string            `json:"orderingKey"`
		} `json:"messages"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, `{"error":"invalid body"}`, http.StatusBadRequest)
		return
	}

	full := topicName(project, topic)
	ids := make([]string, 0, len(in.Messages))
	for _, m := range in.Messages {
		data, err := base64.StdEncoding.DecodeString(m.Data)
		if err != nil {
			http.Error(w, `{"error":"invalid base64 data"}`, http.StatusBadRequest)
			return
		}
		pm := &pubsubpb.PubsubMessage{Data: data, Attributes: m.Attributes, OrderingKey: m.OrderingKey}
		id, err := g.publishOne(r.Context(), full, pm)
		if err != nil {
			http.Error(w, `{"error":`+jsonString(err.Error())+`}`, http.StatusBadGateway)
			return
		}
		ids = append(ids, id)
	}
	writeJSON(w, http.StatusOK, map[string]any{"messageIds": ids})
}
