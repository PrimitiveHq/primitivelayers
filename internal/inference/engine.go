// Package inference implements constraint mining across validated compositions,
// producing constraint suggestions with confidence scores.
package inference

import (
	"fmt"
	"math"
	"sort"

	"github.com/primitivelayers/primitivelayers/internal/compose"
)

// Pattern represents a discovered structural pattern across compositions.
type Pattern struct {
	Type        PatternType `json:"type"`
	Subject     string      `json:"subject"`
	Object      string      `json:"object,omitempty"`
	Frequency   int         `json:"frequency"`
	Coverage    float64     `json:"coverage"`
	Confidence  float64     `json:"confidence"`
	Description string      `json:"description"`
}

// PatternType identifies the kind of pattern discovered.
type PatternType string

const (
	PatternParentChild  PatternType = "parent_child"
	PatternCoOccurrence PatternType = "co_occurrence"
	PatternMaxChildren  PatternType = "max_children"
	PatternAllowedIn    PatternType = "allowed_in"
	PatternCanContain   PatternType = "can_contain"
)

// Suggestion represents a constraint that could be added based on patterns.
type Suggestion struct {
	PrimitiveID    string      `json:"primitive_id"`
	ConstraintType string      `json:"constraint_type"`
	Value          interface{} `json:"value"`
	Confidence     float64     `json:"confidence"`
	Evidence       int         `json:"evidence"`
	Reason         string      `json:"reason"`
}

// InferenceResult holds all discovered patterns and suggestions.
type InferenceResult struct {
	Patterns    []Pattern    `json:"patterns"`
	Suggestions []Suggestion `json:"suggestions"`
	Summary     struct {
		CompositionsAnalyzed int `json:"compositions_analyzed"`
		PatternsFound        int `json:"patterns_found"`
		SuggestionsGenerated int `json:"suggestions_generated"`
	} `json:"summary"`
}

// Engine mines patterns from validated compositions and suggests constraints.
type Engine struct {
	minFrequency  int
	minConfidence float64
}

// NewEngine creates a new inference engine with configurable thresholds.
func NewEngine() *Engine {
	return &Engine{
		minFrequency:  2,
		minConfidence: 0.5,
	}
}

// SetMinFrequency sets the minimum occurrence count for pattern reporting.
func (e *Engine) SetMinFrequency(n int) {
	if n > 0 {
		e.minFrequency = n
	}
}

// SetMinConfidence sets the minimum confidence threshold (0.0-1.0).
func (e *Engine) SetMinConfidence(c float64) {
	if c >= 0 && c <= 1 {
		e.minConfidence = c
	}
}

// Analyze mines patterns across a set of compositions and produces suggestions.
func (e *Engine) Analyze(compositions []*compose.CompositionTree) *InferenceResult {
	result := &InferenceResult{
		Patterns:    make([]Pattern, 0),
		Suggestions: make([]Suggestion, 0),
	}
	result.Summary.CompositionsAnalyzed = len(compositions)

	if len(compositions) == 0 {
		return result
	}

	// Collect structural statistics
	parentChildPairs := make(map[string]int)    // "parent->child" => count
	coOccurrences := make(map[string]int)        // "a+b" => count
	primitiveParents := make(map[string]map[string]int) // child => parent => count
	primitiveChildren := make(map[string][]int)  // parent => child counts per composition
	primitiveAppearances := make(map[string]int) // primitive => compositions containing it

	for _, tree := range compositions {
		primitivesInComp := make(map[string]bool)
		childCounts := make(map[string]int)

		// Walk tree
		walkTree(&tree.Root, "", primitivesInComp, parentChildPairs, childCounts, primitiveParents)

		// Track co-occurrences
		primList := make([]string, 0, len(primitivesInComp))
		for p := range primitivesInComp {
			primList = append(primList, p)
			primitiveAppearances[p]++
		}
		sort.Strings(primList)
		for i := 0; i < len(primList); i++ {
			for j := i + 1; j < len(primList); j++ {
				key := primList[i] + "+" + primList[j]
				coOccurrences[key]++
			}
		}

		// Track child counts per parent
		for parent, count := range childCounts {
			primitiveChildren[parent] = append(primitiveChildren[parent], count)
		}
	}

	totalComps := float64(len(compositions))

	// Parent-child patterns
	for pair, freq := range parentChildPairs {
		if freq < e.minFrequency {
			continue
		}
		parts := splitPair(pair)
		if len(parts) != 2 {
			continue
		}
		parent, child := parts[0], parts[1]
		parentCount := primitiveAppearances[parent]
		coverage := float64(freq) / totalComps
		confidence := float64(freq) / math.Max(float64(parentCount), 1)

		if confidence >= e.minConfidence {
			result.Patterns = append(result.Patterns, Pattern{
				Type:        PatternParentChild,
				Subject:     parent,
				Object:      child,
				Frequency:   freq,
				Coverage:    math.Round(coverage*100) / 100,
				Confidence:  math.Round(confidence*100) / 100,
				Description: fmt.Sprintf("%q contains %q in %d/%d compositions", parent, child, freq, len(compositions)),
			})
		}
	}

	// Co-occurrence patterns
	for pair, freq := range coOccurrences {
		if freq < e.minFrequency {
			continue
		}
		parts := splitCoOccurrence(pair)
		if len(parts) != 2 {
			continue
		}
		coverage := float64(freq) / totalComps
		a, b := parts[0], parts[1]
		aCount := primitiveAppearances[a]
		confidence := float64(freq) / math.Max(float64(aCount), 1)

		if confidence >= e.minConfidence {
			result.Patterns = append(result.Patterns, Pattern{
				Type:        PatternCoOccurrence,
				Subject:     a,
				Object:      b,
				Frequency:   freq,
				Coverage:    math.Round(coverage*100) / 100,
				Confidence:  math.Round(confidence*100) / 100,
				Description: fmt.Sprintf("%q and %q co-occur in %d/%d compositions", a, b, freq, len(compositions)),
			})
		}
	}

	// Generate suggestions from patterns
	// Allowed-in suggestions from parent-child patterns
	childToParents := make(map[string][]string)
	for _, p := range result.Patterns {
		if p.Type == PatternParentChild && p.Confidence >= 0.7 {
			childToParents[p.Object] = append(childToParents[p.Object], p.Subject)
		}
	}
	for child, parents := range childToParents {
		result.Suggestions = append(result.Suggestions, Suggestion{
			PrimitiveID:    child,
			ConstraintType: "allowed_in",
			Value:          parents,
			Confidence:     0.7,
			Evidence:       len(parents),
			Reason:         fmt.Sprintf("%q consistently appears inside %v", child, parents),
		})
	}

	// Can-contain suggestions
	parentToChildren := make(map[string][]string)
	for _, p := range result.Patterns {
		if p.Type == PatternParentChild && p.Confidence >= 0.7 {
			parentToChildren[p.Subject] = append(parentToChildren[p.Subject], p.Object)
		}
	}
	for parent, children := range parentToChildren {
		result.Suggestions = append(result.Suggestions, Suggestion{
			PrimitiveID:    parent,
			ConstraintType: "can_contain",
			Value:          children,
			Confidence:     0.7,
			Evidence:       len(children),
			Reason:         fmt.Sprintf("%q consistently contains %v", parent, children),
		})
	}

	// Max children suggestions from observed distributions
	for parent, counts := range primitiveChildren {
		if len(counts) < e.minFrequency {
			continue
		}
		maxObserved := 0
		for _, c := range counts {
			if c > maxObserved {
				maxObserved = c
			}
		}
		if maxObserved > 0 {
			result.Suggestions = append(result.Suggestions, Suggestion{
				PrimitiveID:    parent,
				ConstraintType: "max_children",
				Value:          maxObserved,
				Confidence:     float64(len(counts)) / totalComps,
				Evidence:       len(counts),
				Reason:         fmt.Sprintf("observed max %d children across %d compositions", maxObserved, len(counts)),
			})
		}
	}

	// Sort suggestions by confidence descending
	sort.Slice(result.Suggestions, func(i, j int) bool {
		return result.Suggestions[i].Confidence > result.Suggestions[j].Confidence
	})

	result.Summary.PatternsFound = len(result.Patterns)
	result.Summary.SuggestionsGenerated = len(result.Suggestions)

	return result
}

func walkTree(inst *compose.PrimitiveInstance, parent string, seen map[string]bool, pairs map[string]int, childCounts map[string]int, primParents map[string]map[string]int) {
	seen[inst.Primitive] = true

	if parent != "" {
		key := parent + "->" + inst.Primitive
		pairs[key]++
		if primParents[inst.Primitive] == nil {
			primParents[inst.Primitive] = make(map[string]int)
		}
		primParents[inst.Primitive][parent]++
	}

	if len(inst.Children) > 0 {
		childCounts[inst.Primitive] += len(inst.Children)
	}

	for _, child := range inst.Children {
		childInst := &compose.PrimitiveInstance{
			Primitive: child.Primitive,
			Children:  child.Children,
		}
		walkTree(childInst, inst.Primitive, seen, pairs, childCounts, primParents)
	}
}

func splitPair(s string) []string {
	for i := 0; i < len(s)-1; i++ {
		if s[i] == '-' && s[i+1] == '>' {
			return []string{s[:i], s[i+2:]}
		}
	}
	return nil
}

func splitCoOccurrence(s string) []string {
	for i := 0; i < len(s); i++ {
		if s[i] == '+' {
			return []string{s[:i], s[i+1:]}
		}
	}
	return nil
}
