package render

import (
	"bytes"
	"fmt"
	"html"
	"strings"

	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
)

// HTMLTarget renders a composition as HTML markup.
type HTMLTarget struct{}

func (t *HTMLTarget) Name() string { return "html" }

func (t *HTMLTarget) Render(tree *compose.CompositionTree, registry *primitives.Registry) (*RenderResult, error) {
	if tree.Root.Primitive == "" {
		return nil, errNilRoot
	}

	count := 0
	maxDepth := 0
	var buf bytes.Buffer

	buf.WriteString("<!DOCTYPE html>\n<html>\n<head>\n")
	buf.WriteString("  <meta charset=\"utf-8\">\n")
	if tree.Metadata != nil && tree.Metadata.Name != "" {
		buf.WriteString(fmt.Sprintf("  <title>%s</title>\n", html.EscapeString(tree.Metadata.Name)))
	} else {
		buf.WriteString("  <title>PrimitiveLayers Composition</title>\n")
	}
	buf.WriteString("  <style>\n")
	buf.WriteString("    .pl-primitive { border: 1px solid #ddd; padding: 8px; margin: 4px; border-radius: 4px; }\n")
	buf.WriteString("    .pl-slot { padding: 4px; }\n")
	buf.WriteString("    .pl-label { font-size: 0.75em; color: #666; margin-bottom: 4px; }\n")
	buf.WriteString("  </style>\n")
	buf.WriteString("</head>\n<body>\n")

	renderHTMLRoot(&buf, &tree.Root, registry, 0, &count, &maxDepth, "  ")

	buf.WriteString("</body>\n</html>")

	return &RenderResult{
		Target: "html",
		Output: buf.String(),
		Metadata: RenderMeta{
			PrimitiveCount: count,
			MaxDepth:       maxDepth,
		},
	}, nil
}

func renderHTMLRoot(buf *bytes.Buffer, inst *compose.PrimitiveInstance, registry *primitives.Registry, depth int, count *int, maxDepth *int, indent string) {
	*count++
	if depth > *maxDepth {
		*maxDepth = depth
	}

	kind := "unknown"
	if p, ok := registry.Get(inst.Primitive); ok {
		kind = string(p.Kind)
	}

	attrs := buildRootDataAttrs(inst)

	buf.WriteString(fmt.Sprintf("%s<div class=\"pl-primitive pl-%s pl-%s\"%s>\n",
		indent,
		html.EscapeString(sanitizeCSS(kind)),
		html.EscapeString(sanitizeCSS(inst.Primitive)),
		attrs,
	))
	buf.WriteString(fmt.Sprintf("%s  <div class=\"pl-label\">%s</div>\n",
		indent,
		html.EscapeString(inst.Primitive),
	))

	if len(inst.Children) > 0 {
		slots := make(map[string][]compose.ChildAssignment)
		for _, child := range inst.Children {
			slotName := child.Slot
			if slotName == "" {
				slotName = "default"
			}
			slots[slotName] = append(slots[slotName], child)
		}

		for slotName, children := range slots {
			buf.WriteString(fmt.Sprintf("%s  <div class=\"pl-slot\" data-slot=\"%s\">\n",
				indent, html.EscapeString(slotName)))
			for i := range children {
				renderHTMLChild(buf, &children[i], registry, depth+1, count, maxDepth, indent+"    ")
			}
			buf.WriteString(fmt.Sprintf("%s  </div>\n", indent))
		}
	}

	buf.WriteString(fmt.Sprintf("%s</div>\n", indent))
}

func renderHTMLChild(buf *bytes.Buffer, child *compose.ChildAssignment, registry *primitives.Registry, depth int, count *int, maxDepth *int, indent string) {
	*count++
	if depth > *maxDepth {
		*maxDepth = depth
	}

	kind := "unknown"
	if p, ok := registry.Get(child.Primitive); ok {
		kind = string(p.Kind)
	}

	attrs := buildChildDataAttrs(child)

	buf.WriteString(fmt.Sprintf("%s<div class=\"pl-primitive pl-%s pl-%s\"%s>\n",
		indent,
		html.EscapeString(sanitizeCSS(kind)),
		html.EscapeString(sanitizeCSS(child.Primitive)),
		attrs,
	))
	buf.WriteString(fmt.Sprintf("%s  <div class=\"pl-label\">%s</div>\n",
		indent,
		html.EscapeString(child.Primitive),
	))

	if len(child.Children) > 0 {
		slots := make(map[string][]compose.ChildAssignment)
		for _, c := range child.Children {
			slotName := c.Slot
			if slotName == "" {
				slotName = "default"
			}
			slots[slotName] = append(slots[slotName], c)
		}

		for slotName, children := range slots {
			buf.WriteString(fmt.Sprintf("%s  <div class=\"pl-slot\" data-slot=\"%s\">\n",
				indent, html.EscapeString(slotName)))
			for i := range children {
				renderHTMLChild(buf, &children[i], registry, depth+1, count, maxDepth, indent+"    ")
			}
			buf.WriteString(fmt.Sprintf("%s  </div>\n", indent))
		}
	}

	buf.WriteString(fmt.Sprintf("%s</div>\n", indent))
}

func buildRootDataAttrs(inst *compose.PrimitiveInstance) string {
	var attrs strings.Builder
	attrs.WriteString(fmt.Sprintf(` data-primitive="%s"`, html.EscapeString(inst.Primitive)))
	if inst.InstanceID != "" {
		attrs.WriteString(fmt.Sprintf(` data-instance-id="%s"`, html.EscapeString(inst.InstanceID)))
	}
	if inst.Version != "" {
		attrs.WriteString(fmt.Sprintf(` data-version="%s"`, html.EscapeString(inst.Version)))
	}
	return attrs.String()
}

func buildChildDataAttrs(child *compose.ChildAssignment) string {
	var attrs strings.Builder
	attrs.WriteString(fmt.Sprintf(` data-primitive="%s"`, html.EscapeString(child.Primitive)))
	if child.InstanceID != "" {
		attrs.WriteString(fmt.Sprintf(` data-instance-id="%s"`, html.EscapeString(child.InstanceID)))
	}
	if child.Version != "" {
		attrs.WriteString(fmt.Sprintf(` data-version="%s"`, html.EscapeString(child.Version)))
	}
	return attrs.String()
}

func sanitizeCSS(s string) string {
	return strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			return r
		}
		return '-'
	}, s)
}
