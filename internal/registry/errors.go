package registry

import (
	"errors"
	"strings"

	"github.com/primitivelayers/primitivelayers/pkg/primitives"
)

var (
	ErrOrgExists    = errors.New("organization already exists")
	ErrOrgNotFound  = errors.New("organization not found")
	ErrNotFound     = errors.New("primitive not found")
	ErrUnauthorized = errors.New("unauthorized: invalid API key")
)

// matchScore computes a simple relevance score for search matching.
func matchScore(query string, p *primitives.Primitive) float64 {
	if query == "" {
		return 1.0
	}

	query = strings.ToLower(query)
	score := 0.0

	if strings.Contains(strings.ToLower(p.ID), query) {
		score += 10.0
	}
	if strings.Contains(strings.ToLower(p.Intent.Primary), query) {
		score += 5.0
	}
	if strings.Contains(strings.ToLower(p.Intent.Description), query) {
		score += 3.0
	}
	if strings.Contains(strings.ToLower(string(p.Kind)), query) {
		score += 2.0
	}
	if p.Metadata != nil {
		if strings.Contains(strings.ToLower(p.Metadata.DisplayName), query) {
			score += 4.0
		}
		for _, tag := range p.Metadata.Tags {
			if strings.Contains(strings.ToLower(tag), query) {
				score += 1.0
			}
		}
	}

	return score
}
