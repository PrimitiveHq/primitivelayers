package render

import (
	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
)

// JSONTreeTarget renders a composition as a JSON tree with resolved metadata.
type JSONTreeTarget struct{}

func (t *JSONTreeTarget) Name() string { return "json-tree" }

func (t *JSONTreeTarget) Render(tree *compose.CompositionTree, registry *primitives.Registry) (*RenderResult, error) {
	if tree.Root.Primitive == "" {
		return nil, errNilRoot
	}

	count := 0
	maxDepth := 0
	output := renderJSONRoot(&tree.Root, registry, 0, &count, &maxDepth)

	// Include data pipe info
	pipes := make([]map[string]interface{}, 0, len(tree.DataPipes))
	for _, dp := range tree.DataPipes {
		pipe := map[string]interface{}{
			"from": map[string]string{
				"instance_id": dp.From.InstanceID,
				"port":        dp.From.Port,
			},
			"to": map[string]string{
				"instance_id": dp.To.InstanceID,
				"port":        dp.To.Port,
			},
		}
		if dp.Transform != nil {
			pipe["transform"] = map[string]string{
				"type":       dp.Transform.Type,
				"expression": dp.Transform.Expression,
			}
		}
		pipes = append(pipes, pipe)
	}

	result := map[string]interface{}{
		"tree":       output,
		"data_pipes": pipes,
	}
	if tree.Metadata != nil {
		result["metadata"] = tree.Metadata
	}

	return &RenderResult{
		Target: "json-tree",
		Output: result,
		Metadata: RenderMeta{
			PrimitiveCount: count,
			MaxDepth:       maxDepth,
		},
	}, nil
}

func renderJSONRoot(inst *compose.PrimitiveInstance, registry *primitives.Registry, depth int, count *int, maxDepth *int) map[string]interface{} {
	*count++
	if depth > *maxDepth {
		*maxDepth = depth
	}

	node := map[string]interface{}{
		"primitive":   inst.Primitive,
		"instance_id": inst.InstanceID,
		"depth":       depth,
		"config":      inst.Config,
	}

	if inst.Version != "" {
		node["version"] = inst.Version
	}

	if p, ok := registry.Get(inst.Primitive); ok {
		node["kind"] = p.Kind
		node["intent"] = p.Intent.Primary
		if p.Metadata != nil && p.Metadata.DisplayName != "" {
			node["display_name"] = p.Metadata.DisplayName
		}
	}

	if len(inst.Children) > 0 {
		slots := make(map[string][]map[string]interface{})
		for _, child := range inst.Children {
			slotName := child.Slot
			if slotName == "" {
				slotName = "default"
			}
			childNode := renderJSONChild(&child, registry, depth+1, count, maxDepth)
			slots[slotName] = append(slots[slotName], childNode)
		}
		node["slots"] = slots
	}

	return node
}

func renderJSONChild(child *compose.ChildAssignment, registry *primitives.Registry, depth int, count *int, maxDepth *int) map[string]interface{} {
	*count++
	if depth > *maxDepth {
		*maxDepth = depth
	}

	node := map[string]interface{}{
		"primitive":   child.Primitive,
		"instance_id": child.InstanceID,
		"depth":       depth,
		"config":      child.Config,
	}

	if child.Version != "" {
		node["version"] = child.Version
	}

	if p, ok := registry.Get(child.Primitive); ok {
		node["kind"] = p.Kind
		node["intent"] = p.Intent.Primary
		if p.Metadata != nil && p.Metadata.DisplayName != "" {
			node["display_name"] = p.Metadata.DisplayName
		}
	}

	if len(child.Children) > 0 {
		slots := make(map[string][]map[string]interface{})
		for _, c := range child.Children {
			slotName := c.Slot
			if slotName == "" {
				slotName = "default"
			}
			childNode := renderJSONChild(&c, registry, depth+1, count, maxDepth)
			slots[slotName] = append(slots[slotName], childNode)
		}
		node["slots"] = slots
	}

	return node
}
