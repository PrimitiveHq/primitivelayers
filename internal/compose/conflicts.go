package compose

import "fmt"

func (e *Engine) checkConflicts(tree *CompositionTree, counts map[string]int) []ValidationError {
	var errors []ValidationError
	seen := make(map[string]bool)

	for primID := range counts {
		def, ok := e.registry.Get(primID)
		if !ok || def.Constraints == nil {
			continue
		}

		for _, conflict := range def.Constraints.ConflictsWith {
			if counts[conflict] > 0 {
				// Build a canonical key from sorted pair to avoid duplicates
				a, b := primID, conflict
				if a > b {
					a, b = b, a
				}
				key := a + "|" + b
				if seen[key] {
					continue
				}
				seen[key] = true

				errors = append(errors, ValidationError{
					Code:       ErrConflict,
					Path:       "$",
					Message:    fmt.Sprintf("Primitive %q conflicts with %q", primID, conflict),
					Primitive:  primID,
					Constraint: "conflicts_with",
					Suggestion: fmt.Sprintf("Remove either %q or %q from the composition", primID, conflict),
				})
			}
		}
	}

	return errors
}
