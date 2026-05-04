package compose

import (
	"fmt"
	"time"

	"github.com/primitivelayers/primitivelayers/pkg/primitives"
)

// checkDeprecations checks for deprecated and sunset primitives in the composition.
// Deprecated primitives produce warnings; sunset primitives produce errors.
func (e *Engine) checkDeprecations(tree *CompositionTree) ([]ValidationError, []ValidationWarning) {
	var errors []ValidationError
	var warnings []ValidationWarning
	now := time.Now().UTC()

	errs, warns := e.checkInstanceDeprecation(tree.Root.Primitive, "$.root", now)
	errors = append(errors, errs...)
	warnings = append(warnings, warns...)

	childErrs, childWarns := e.checkChildDeprecations(tree.Root.Children, "$.root", now, 0)
	errors = append(errors, childErrs...)
	warnings = append(warnings, childWarns...)

	return errors, warnings
}

func (e *Engine) checkInstanceDeprecation(primID, jsonPath string, now time.Time) ([]ValidationError, []ValidationWarning) {
	var errors []ValidationError
	var warnings []ValidationWarning

	p, ok := e.registry.Get(primID)
	if !ok {
		return errors, warnings
	}

	state := p.GetDeprecationState(now)
	switch state {
	case primitives.DeprecationSunset:
		msg := fmt.Sprintf("Primitive %q has passed its sunset date and must not be used", primID)
		if p.Metadata.ReplacementID != "" {
			msg += fmt.Sprintf("; use %q instead", p.Metadata.ReplacementID)
		}
		errors = append(errors, ValidationError{
			Code:      ErrSunsetPrimitive,
			Path:      jsonPath,
			Message:   msg,
			Primitive: primID,
		})
	case primitives.DeprecationActive:
		msg := fmt.Sprintf("Primitive %q is deprecated", primID)
		if p.Metadata.SunsetDate != "" {
			msg += fmt.Sprintf(" (sunset: %s)", p.Metadata.SunsetDate)
		}
		if p.Metadata.ReplacementID != "" {
			msg += fmt.Sprintf("; use %q instead", p.Metadata.ReplacementID)
		}
		warnings = append(warnings, ValidationWarning{
			Code:     ErrDeprecatedPrimitive,
			Path:     jsonPath,
			Message:  msg,
			Severity: "warning",
		})
	}

	return errors, warnings
}

func (e *Engine) checkChildDeprecations(children []ChildAssignment, parentPath string, now time.Time, depth int) ([]ValidationError, []ValidationWarning) {
	var errors []ValidationError
	var warnings []ValidationWarning

	if depth > e.maxDepth {
		return errors, warnings
	}

	for i, child := range children {
		childPath := fmt.Sprintf("%s.children[%d]", parentPath, i)
		errs, warns := e.checkInstanceDeprecation(child.Primitive, childPath, now)
		errors = append(errors, errs...)
		warnings = append(warnings, warns...)

		if len(child.Children) > 0 {
			grandErrs, grandWarns := e.checkChildDeprecations(child.Children, childPath, now, depth+1)
			errors = append(errors, grandErrs...)
			warnings = append(warnings, grandWarns...)
		}
	}

	return errors, warnings
}
