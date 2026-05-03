package compose

import (
	"fmt"

	"github.com/primitivelayers/primitivelayers/pkg/primitives"
)

func (e *Engine) checkDataPipes(tree *CompositionTree) []ValidationError {
	var errors []ValidationError

	// Collect all instance IDs
	instanceIDs := make(map[string]string) // instanceID -> primitiveID
	e.collectInstanceIDs(&tree.Root, instanceIDs)

	for i, pipe := range tree.DataPipes {
		pipePath := fmt.Sprintf("$.data_pipes[%d]", i)

		// Validate transform if present
		if pipe.Transform != nil {
			if !isValidTransformType(pipe.Transform.Type) {
				errors = append(errors, ValidationError{
					Code:       "INVALID_TRANSFORM_TYPE",
					Path:       pipePath + ".transform.type",
					Message:    fmt.Sprintf("Unknown transform type %q; allowed: jmespath, jsonpath, identity", pipe.Transform.Type),
					Suggestion: "Use one of: jmespath, jsonpath, identity",
				})
			}
			// Cap transform expressions at 1024 characters to prevent excessive
		// memory use and potential ReDoS in downstream expression evaluators.
		if len(pipe.Transform.Expression) > 1024 {
				errors = append(errors, ValidationError{
					Code:    "EXPRESSION_TOO_LONG",
					Path:    pipePath + ".transform.expression",
					Message: fmt.Sprintf("Transform expression is %d characters but maximum is 1024", len(pipe.Transform.Expression)),
				})
			}
		}

		// Check from endpoint
		fromPrimID, ok := instanceIDs[pipe.From.InstanceID]
		if !ok {
			errors = append(errors, ValidationError{
				Code:    "INVALID_PIPE",
				Path:    pipePath + ".from",
				Message: fmt.Sprintf("Instance %q not found in composition", pipe.From.InstanceID),
			})
			continue
		}

		// Check to endpoint
		toPrimID, ok := instanceIDs[pipe.To.InstanceID]
		if !ok {
			errors = append(errors, ValidationError{
				Code:    "INVALID_PIPE",
				Path:    pipePath + ".to",
				Message: fmt.Sprintf("Instance %q not found in composition", pipe.To.InstanceID),
			})
			continue
		}

		// Check ports exist
		fromDef, fromOk := e.registry.Get(fromPrimID)
		toDef, toOk := e.registry.Get(toPrimID)

		if fromOk && !hasOutputPort(fromDef, pipe.From.Port) {
			errors = append(errors, ValidationError{
				Code:    "INVALID_PORT",
				Path:    pipePath + ".from.port",
				Message: fmt.Sprintf("Primitive %q has no output port %q", fromPrimID, pipe.From.Port),
			})
		}

		if toOk && !hasInputPort(toDef, pipe.To.Port) {
			errors = append(errors, ValidationError{
				Code:    "INVALID_PORT",
				Path:    pipePath + ".to.port",
				Message: fmt.Sprintf("Primitive %q has no input port %q", toPrimID, pipe.To.Port),
			})
		}
	}

	return errors
}

func (e *Engine) collectInstanceIDs(inst *PrimitiveInstance, ids map[string]string) {
	e.collectInstanceIDsDepth(inst, ids, 0)
}

func (e *Engine) collectInstanceIDsDepth(inst *PrimitiveInstance, ids map[string]string, depth int) {
	if depth > e.maxDepth {
		return
	}
	if inst.InstanceID != "" {
		ids[inst.InstanceID] = inst.Primitive
	}
	for _, child := range inst.Children {
		childInst := &PrimitiveInstance{
			Primitive:  child.Primitive,
			InstanceID: child.InstanceID,
			Children:   child.Children,
		}
		e.collectInstanceIDsDepth(childInst, ids, depth+1)
	}
}

func hasOutputPort(p *primitives.Primitive, portName string) bool {
	for _, port := range p.Schema.OutputPorts {
		if port.Name == portName {
			return true
		}
	}
	return false
}

func hasInputPort(p *primitives.Primitive, portName string) bool {
	for _, port := range p.Schema.InputPorts {
		if port.Name == portName {
			return true
		}
	}
	return false
}

func isValidTransformType(t string) bool {
	switch t {
	case "jmespath", "jsonpath", "identity":
		return true
	default:
		return false
	}
}
