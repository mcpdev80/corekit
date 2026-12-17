// SPDX-License-Identifier: Apache-2.0
// Adapted and modified for CoreKit from BaseHarbor (Apache-2.0).
// See docs/reuse.md for source attribution and changes.

// Package authorization evaluates caller-defined role grants for one trusted scope.
package authorization

import (
	"errors"
	"strings"
)

// Permission identifies a consumer-owned action. Matching is exact.
type Permission string

// Rule expresses grants and explicit denials for a role. No roles or permissions
// are defined by CoreKit.
type Rule struct {
	Allow []Permission
	Deny  []Permission
}

type ruleSet struct {
	allow map[Permission]struct{}
	deny  map[Permission]struct{}
}

// Service is an immutable, default-deny role evaluator. It does not authenticate
// identities, resolve a tenant or look up resource-specific ACLs.
type Service struct {
	rules map[string]ruleSet
}

// NewService copies and validates trusted configuration. Empty configuration is
// permitted and grants nothing. Explicit denials take precedence over grants.
func NewService(rules map[string]Rule) (*Service, error) {
	compiled := make(map[string]ruleSet, len(rules))
	for role, rule := range rules {
		if strings.TrimSpace(role) == "" {
			return nil, errors.New("empty authorization role")
		}
		allow, err := permissions(rule.Allow)
		if err != nil {
			return nil, err
		}
		deny, err := permissions(rule.Deny)
		if err != nil {
			return nil, err
		}
		compiled[role] = ruleSet{allow: allow, deny: deny}
	}
	return &Service{rules: compiled}, nil
}

func permissions(values []Permission) (map[Permission]struct{}, error) {
	result := make(map[Permission]struct{}, len(values))
	for _, permission := range values {
		if strings.TrimSpace(string(permission)) == "" {
			return nil, errors.New("empty authorization permission")
		}
		result[permission] = struct{}{}
	}
	return result, nil
}

// Allowed only evaluates roles already resolved for the authenticated selected
// scope. Never pass raw untrusted group claims or roles from other tenants.
func (s *Service) Allowed(roles []string, permission Permission) bool {
	if s == nil || permission == "" {
		return false
	}
	allowed := false
	for _, role := range roles {
		rule := s.rules[role]
		if _, denied := rule.deny[permission]; denied {
			return false
		}
		if _, granted := rule.allow[permission]; granted {
			allowed = true
		}
	}
	return allowed
}

// PermissionError carries the requested action internally.
type PermissionError struct {
	Permission Permission
}

func (e *PermissionError) Error() string { return "forbidden" }

// Authorize returns an explicit denial if no grant exists or a role denies it.
func (s *Service) Authorize(roles []string, permission Permission) error {
	if s.Allowed(roles, permission) {
		return nil
	}
	return &PermissionError{Permission: permission}
}
