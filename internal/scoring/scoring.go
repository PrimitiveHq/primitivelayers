// Package scoring computes cost and complexity metrics for composition trees.
package scoring

import (
	"fmt"
	"math"
	"strings"

	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
)

// Score holds the computed metrics for a composition.
type Score struct {
	// Overall composite score (0-100, lower is simpler)
	Overall float64 `json:"overall"`
	// Rating is a traffic-light rating: green, yellow, red
	Rating string `json:"rating"`

	Depth              int     `json:"depth"`
	Breadth            int     `json:"breadth"`
	PrimitiveCount     int     `json:"primitive_count"`
	UniquePrimitives   int     `json:"unique_primitives"`
	UniqueRatio        float64 `json:"unique_ratio"`
	PipeDensity        float64 `json:"pipe_density"`
	ConstraintCoverage float64 `json:"constraint_coverage"`
	NestingComplexity  float64 `json:"nesting_complexity"`
}

// Thresholds defines score thresholds for traffic-light ratings.
type Thresholds struct {
	Green  float64 `json:"green"`
	Yellow float64 `json:"yellow"`
}

// DefaultThresholds returns standard thresholds.
func DefaultThresholds() Thresholds {
	return Thresholds{Green: 30, Yellow: 60}
}

// ScoreComposition computes complexity metrics for a composition tree.
func ScoreComposition(tree *compose.CompositionTree, registry *primitives.Registry) *Score {
	s := &Score{}

	// Count primitives and depth
	primitiveCounts := make(map[string]int)
	s.Depth = computeDepth(&tree.Root, 1)
	s.PrimitiveCount = countPrimitives(&tree.Root, primitiveCounts)
	s.UniquePrimitives = len(primitiveCounts)
	s.Breadth = computeBreadth(&tree.Root)

	// Unique ratio
	if s.PrimitiveCount > 0 {
		s.UniqueRatio = float64(s.UniquePrimitives) / float64(s.PrimitiveCount)
	}

	// Pipe density: pipes per primitive
	if s.PrimitiveCount > 0 {
		s.PipeDensity = float64(len(tree.DataPipes)) / float64(s.PrimitiveCount)
	}

	// Constraint coverage: fraction of primitives with constraints defined
	if registry != nil && s.UniquePrimitives > 0 {
		withConstraints := 0
		for id := range primitiveCounts {
			if p, ok := registry.Get(id); ok && p.Constraints != nil {
				withConstraints++
			}
		}
		s.ConstraintCoverage = float64(withConstraints) / float64(s.UniquePrimitives)
	}

	// Nesting complexity: sum of (depth_of_node * children_count_at_node) normalized
	s.NestingComplexity = computeNestingComplexity(&tree.Root, 1)

	// Overall score: weighted combination
	depthScore := math.Min(float64(s.Depth)/10.0, 1.0) * 25
	breadthScore := math.Min(float64(s.Breadth)/20.0, 1.0) * 15
	countScore := math.Min(float64(s.PrimitiveCount)/50.0, 1.0) * 20
	pipeScore := math.Min(s.PipeDensity/1.0, 1.0) * 15
	nestScore := math.Min(s.NestingComplexity/50.0, 1.0) * 15
	coverageBonus := (1.0 - s.ConstraintCoverage) * 10

	s.Overall = math.Round((depthScore+breadthScore+countScore+pipeScore+nestScore+coverageBonus)*100) / 100

	// Rating
	thresholds := DefaultThresholds()
	s.Rating = computeRating(s.Overall, thresholds)

	return s
}

func computeRating(score float64, t Thresholds) string {
	if score <= t.Green {
		return "green"
	}
	if score <= t.Yellow {
		return "yellow"
	}
	return "red"
}

func computeDepth(inst *compose.PrimitiveInstance, current int) int {
	maxDepth := current
	for _, child := range inst.Children {
		childInst := &compose.PrimitiveInstance{
			Primitive: child.Primitive,
			Children:  child.Children,
		}
		d := computeDepth(childInst, current+1)
		if d > maxDepth {
			maxDepth = d
		}
	}
	return maxDepth
}

func computeBreadth(inst *compose.PrimitiveInstance) int {
	maxBreadth := len(inst.Children)
	for _, child := range inst.Children {
		childInst := &compose.PrimitiveInstance{
			Primitive: child.Primitive,
			Children:  child.Children,
		}
		b := computeBreadth(childInst)
		if b > maxBreadth {
			maxBreadth = b
		}
	}
	return maxBreadth
}

func countPrimitives(inst *compose.PrimitiveInstance, counts map[string]int) int {
	total := 1
	counts[inst.Primitive]++
	for _, child := range inst.Children {
		childInst := &compose.PrimitiveInstance{
			Primitive: child.Primitive,
			Children:  child.Children,
		}
		total += countPrimitives(childInst, counts)
	}
	return total
}

func computeNestingComplexity(inst *compose.PrimitiveInstance, depth int) float64 {
	complexity := float64(depth * len(inst.Children))
	for _, child := range inst.Children {
		childInst := &compose.PrimitiveInstance{
			Primitive: child.Primitive,
			Children:  child.Children,
		}
		complexity += computeNestingComplexity(childInst, depth+1)
	}
	return complexity
}

// FormatCLI produces a human-readable CLI output for the score.
func FormatCLI(s *Score) string {
	var sb strings.Builder

	icon := "🟢"
	switch s.Rating {
	case "yellow":
		icon = "🟡"
	case "red":
		icon = "🔴"
	}

	sb.WriteString(fmt.Sprintf("%s Composition Score: %.1f/100 (%s)\n\n", icon, s.Overall, s.Rating))
	sb.WriteString(fmt.Sprintf("  Depth:               %d\n", s.Depth))
	sb.WriteString(fmt.Sprintf("  Breadth:             %d\n", s.Breadth))
	sb.WriteString(fmt.Sprintf("  Primitive Count:     %d\n", s.PrimitiveCount))
	sb.WriteString(fmt.Sprintf("  Unique Primitives:   %d (%.0f%%)\n", s.UniquePrimitives, s.UniqueRatio*100))
	sb.WriteString(fmt.Sprintf("  Pipe Density:        %.2f\n", s.PipeDensity))
	sb.WriteString(fmt.Sprintf("  Constraint Coverage: %.0f%%\n", s.ConstraintCoverage*100))
	sb.WriteString(fmt.Sprintf("  Nesting Complexity:  %.1f\n", s.NestingComplexity))

	return sb.String()
}
