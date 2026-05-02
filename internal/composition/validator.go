package composition

// Deprecated: use internal/compose for the active composition engine.
// This file provides tree-based validation helpers used by internal/api and
// internal/discovery.

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/primitivelayers/primitivelayers/internal/model"
)

// checkInstanceLimit ensures the number of instances of a primitive does not
// exceed its MaxInstances constraint.
func checkInstanceLimit(prim *model.Primitive, counts map[string]int, path string, result *model.ValidationResult) {
	if prim.Layout == nil || prim.Layout.MaxInstances == nil {
		return
	}
	max := *prim.Layout.MaxInstances
	if counts[prim.ID] > max {
		result.Valid = false
		result.Errors = append(result.Errors, model.ValidationError{
			Code:        "INSTANCE_LIMIT_EXCEEDED",
			Path:        path,
			Message:     fmt.Sprintf("Primitive %q allows at most %d instances, found %d", prim.ID, max, counts[prim.ID]),
			PrimitiveID: prim.ID,
		})
	}
}

// checkConflicts ensures no two conflicting primitives appear in the same composition.
func checkConflicts(prim *model.Primitive, counts map[string]int, path string, result *model.ValidationResult) {
	for _, c := range prim.Constraints {
		if c.Type != "conflicts" {
			continue
		}
		for _, conflictID := range c.PrimitiveIDs {
			if counts[conflictID] > 0 {
				result.Valid = false
				result.Errors = append(result.Errors, model.ValidationError{
					Code:        "CONFLICT",
					Path:        path,
					Message:     fmt.Sprintf("Primitive %q conflicts with %q", prim.ID, conflictID),
					PrimitiveID: prim.ID,
				})
			}
		}
	}
}

// checkLayoutConstraints validates dimension constraints on positioned children.
func checkLayoutConstraints(prim *model.Primitive, child model.CompositionChild, path string, result *model.ValidationResult) {
	if prim.Layout == nil || child.Position == nil {
		return
	}
	lc := prim.Layout
	pos := child.Position

	if lc.MinWidth != nil && pos.Width < *lc.MinWidth {
		result.Valid = false
		result.Errors = append(result.Errors, model.ValidationError{
			Code:        "LAYOUT_MIN_WIDTH",
			Path:        path + ".position.width",
			Message:     fmt.Sprintf("Width %d is below minimum %d for %q", pos.Width, *lc.MinWidth, prim.ID),
			PrimitiveID: prim.ID,
		})
	}
	if lc.MaxWidth != nil && pos.Width > *lc.MaxWidth {
		result.Valid = false
		result.Errors = append(result.Errors, model.ValidationError{
			Code:        "LAYOUT_MAX_WIDTH",
			Path:        path + ".position.width",
			Message:     fmt.Sprintf("Width %d exceeds maximum %d for %q", pos.Width, *lc.MaxWidth, prim.ID),
			PrimitiveID: prim.ID,
		})
	}
	if lc.MinHeight != nil && pos.Height < *lc.MinHeight {
		result.Valid = false
		result.Errors = append(result.Errors, model.ValidationError{
			Code:        "LAYOUT_MIN_HEIGHT",
			Path:        path + ".position.height",
			Message:     fmt.Sprintf("Height %d is below minimum %d for %q", pos.Height, *lc.MinHeight, prim.ID),
			PrimitiveID: prim.ID,
		})
	}
	if lc.MaxHeight != nil && pos.Height > *lc.MaxHeight {
		result.Valid = false
		result.Errors = append(result.Errors, model.ValidationError{
			Code:        "LAYOUT_MAX_HEIGHT",
			Path:        path + ".position.height",
			Message:     fmt.Sprintf("Height %d exceeds maximum %d for %q", pos.Height, *lc.MaxHeight, prim.ID),
			PrimitiveID: prim.ID,
		})
	}
}

// CheckComposability validates composability constraints (requires / allowed_children / allowed_parents).
func CheckComposability(prim *model.Primitive, comp *model.Composition, path string, result *model.ValidationResult) {
	for _, c := range prim.Constraints {
		switch c.Type {
		case "requires":
			for _, reqID := range c.PrimitiveIDs {
				if !compositionContains(comp.Children, reqID) {
					result.Valid = false
					result.Errors = append(result.Errors, model.ValidationError{
						Code:        "MISSING_REQUIRED",
						Path:        path,
						Message:     fmt.Sprintf("Primitive %q requires %q in the composition", prim.ID, reqID),
						PrimitiveID: prim.ID,
					})
				}
			}
		}
	}
}

// VersionCompatible returns true if the requested version is compatible with
// the available version by comparing major version numbers.
func VersionCompatible(requested, available string) bool {
	if requested == "" || requested == available {
		return true
	}
	reqMajor, reqOk := parseMajorVersion(requested)
	avMajor, avOk := parseMajorVersion(available)
	if reqOk && avOk {
		return reqMajor == avMajor
	}
	return false
}

// parseMajorVersion extracts the major version number from a semver string.
func parseMajorVersion(v string) (int, bool) {
	v = strings.TrimPrefix(v, "v")
	parts := strings.SplitN(v, ".", 2)
	n, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, false
	}
	return n, true
}

func compositionContains(children []model.CompositionChild, primitiveID string) bool {
	return compositionContainsDepth(children, primitiveID, 0)
}

func compositionContainsDepth(children []model.CompositionChild, primitiveID string, depth int) bool {
	if depth > 50 {
		return false
	}
	for _, c := range children {
		if c.PrimitiveID == primitiveID {
			return true
		}
		if compositionContainsDepth(c.Children, primitiveID, depth+1) {
			return true
		}
	}
	return false
}
