// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package service

import (
	"fmt"
	"strings"
	"sync"

	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
	"github.com/zyvorai/zyvor-revati/backend/internal/jsonschema"
)

// InvalidPayloadError is returned by AcceptEvent when the event's data does not
// satisfy the payload schema of the policy it matches. The event is not stored.
type InvalidPayloadError struct {
	PolicyID   string
	Violations []string
}

func (e *InvalidPayloadError) Error() string {
	return fmt.Sprintf("payload does not match the schema of policy %q: %s", e.PolicyID, strings.Join(e.Violations, "; "))
}

// validatorCache avoids recompiling a policy's schema (and its regexps) on every
// accepted event. Entries are keyed by tenant, policy id and the policy's
// updated_at, so editing a policy naturally invalidates its entry.
type validatorCache struct {
	mu sync.Mutex
	m  map[string]*jsonschema.Validator
}

const validatorCacheMax = 256

func (c *validatorCache) get(p domain.Policy) (*jsonschema.Validator, error) {
	key := fmt.Sprintf("%s/%s/%d", p.TenantID, p.ID, p.UpdatedAt.UnixNano())
	c.mu.Lock()
	defer c.mu.Unlock()
	if v, ok := c.m[key]; ok {
		return v, nil
	}
	v, err := jsonschema.Compile(p.PayloadSchema)
	if err != nil {
		return nil, err
	}
	if c.m == nil || len(c.m) >= validatorCacheMax {
		c.m = map[string]*jsonschema.Validator{}
	}
	c.m[key] = v
	return v, nil
}

// checkPayload enforces p's payload schema against data. No schema means no
// check. A stored schema that no longer compiles must not block ingestion (that
// would lose events), so it is logged and the event is accepted.
func (s *Service) checkPayload(p domain.Policy, data map[string]any) error {
	if len(p.PayloadSchema) == 0 {
		return nil
	}
	v, err := s.validators.get(p)
	if err != nil {
		s.log().Error("policy payload schema is invalid; accepting the event unvalidated", "tenant_id", p.TenantID, "policy_id", p.ID, "error", err)
		return nil
	}
	if violations := v.Validate(data); len(violations) > 0 {
		return &InvalidPayloadError{PolicyID: p.ID, Violations: violations}
	}
	return nil
}
