// Package depgraph builds a dependency DAG from primitive constraint relationships
// (requires, can_contain, allowed_in) and provides impact analysis, cycle detection,
// and graph export in DOT/SVG formats.
package depgraph

import (
	"fmt"
	"sort"
	"strings"

	"github.com/primitivelayers/primitivelayers/pkg/primitives"
)

// EdgeType classifies the relationship between primitives.
type EdgeType string

const (
	EdgeCanContain EdgeType = "can_contain"
	EdgeAllowedIn  EdgeType = "allowed_in"
	EdgeRequires   EdgeType = "requires"
)

// Edge represents a directed relationship between two primitives.
type Edge struct {
	From string   `json:"from"`
	To   string   `json:"to"`
	Type EdgeType `json:"type"`
}

// Node represents a primitive in the dependency graph.
type Node struct {
	ID          string   `json:"id"`
	Kind        string   `json:"kind"`
	Version     string   `json:"version"`
	InDegree    int      `json:"in_degree"`
	OutDegree   int      `json:"out_degree"`
}

// Graph is a directed acyclic graph of primitive dependencies.
type Graph struct {
	Nodes    map[string]*Node `json:"nodes"`
	Edges    []Edge           `json:"edges"`
	AdjList  map[string][]Edge `json:"-"`
	RevAdj   map[string][]Edge `json:"-"`
	HasCycle bool              `json:"has_cycle"`
	Cycles   [][]string        `json:"cycles,omitempty"`
}

// ImpactResult describes the impact of changing a primitive.
type ImpactResult struct {
	PrimitiveID       string            `json:"primitive_id"`
	DirectDependents  []string          `json:"direct_dependents"`
	TransitiveDeps    []string          `json:"transitive_dependents"`
	AffectedCount     int               `json:"affected_count"`
	BreakingSeverity  string            `json:"breaking_severity"` // "none", "low", "medium", "high", "critical"
	Recommendations   []string          `json:"recommendations,omitempty"`
}

// BuildGraph constructs a dependency graph from a primitive registry.
func BuildGraph(registry *primitives.Registry) *Graph {
	g := &Graph{
		Nodes:   make(map[string]*Node),
		AdjList: make(map[string][]Edge),
		RevAdj:  make(map[string][]Edge),
	}

	prims := registry.List()

	// Create nodes
	for _, p := range prims {
		g.Nodes[p.ID] = &Node{
			ID:      p.ID,
			Kind:    string(p.Kind),
			Version: p.Version,
		}
	}

	// Create edges from constraints
	for _, p := range prims {
		if p.Constraints == nil {
			continue
		}

		// can_contain: this primitive -> contained primitives
		for _, pattern := range p.Constraints.CanContain {
			for _, target := range prims {
				if matchesPattern(target.ID, pattern) && target.ID != p.ID {
					g.addEdge(p.ID, target.ID, EdgeCanContain)
				}
			}
		}

		// allowed_in: this primitive -> parent primitives (reverse direction)
		for _, pattern := range p.Constraints.AllowedIn {
			for _, target := range prims {
				if matchesPattern(target.ID, pattern) && target.ID != p.ID {
					g.addEdge(target.ID, p.ID, EdgeAllowedIn)
				}
			}
		}

		// requires: this primitive -> required primitives
		for _, req := range p.Constraints.Requires {
			if req.PrimitiveID != "" {
				g.addEdge(p.ID, req.PrimitiveID, EdgeRequires)
			}
		}
	}

	// Detect cycles
	g.detectCycles()

	return g
}

func (g *Graph) addEdge(from, to string, edgeType EdgeType) {
	edge := Edge{From: from, To: to, Type: edgeType}
	g.Edges = append(g.Edges, edge)
	g.AdjList[from] = append(g.AdjList[from], edge)
	g.RevAdj[to] = append(g.RevAdj[to], edge)

	if node, ok := g.Nodes[from]; ok {
		node.OutDegree++
	}
	if node, ok := g.Nodes[to]; ok {
		node.InDegree++
	}
}

// Impact computes the impact of modifying a primitive.
func (g *Graph) Impact(primitiveID string) *ImpactResult {
	result := &ImpactResult{
		PrimitiveID: primitiveID,
	}

	if _, ok := g.Nodes[primitiveID]; !ok {
		result.BreakingSeverity = "none"
		return result
	}

	// Direct dependents (primitives that reference this one)
	directSet := make(map[string]bool)
	for _, edge := range g.RevAdj[primitiveID] {
		directSet[edge.From] = true
	}
	for id := range directSet {
		result.DirectDependents = append(result.DirectDependents, id)
	}
	sort.Strings(result.DirectDependents)

	// Transitive dependents (BFS)
	transitiveSet := make(map[string]bool)
	queue := make([]string, 0)
	for id := range directSet {
		queue = append(queue, id)
		transitiveSet[id] = true
	}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for _, edge := range g.RevAdj[current] {
			if !transitiveSet[edge.From] {
				transitiveSet[edge.From] = true
				queue = append(queue, edge.From)
			}
		}
	}
	for id := range transitiveSet {
		if !directSet[id] {
			result.TransitiveDeps = append(result.TransitiveDeps, id)
		}
	}
	sort.Strings(result.TransitiveDeps)

	result.AffectedCount = len(directSet) + len(result.TransitiveDeps)

	// Determine severity
	switch {
	case result.AffectedCount == 0:
		result.BreakingSeverity = "none"
	case result.AffectedCount <= 2:
		result.BreakingSeverity = "low"
	case result.AffectedCount <= 5:
		result.BreakingSeverity = "medium"
	case result.AffectedCount <= 10:
		result.BreakingSeverity = "high"
	default:
		result.BreakingSeverity = "critical"
	}

	// Recommendations
	if result.AffectedCount > 0 {
		result.Recommendations = append(result.Recommendations,
			fmt.Sprintf("Consider a minor version bump if changes are additive"),
			fmt.Sprintf("Consider a major version bump if changes are breaking"),
		)
	}
	if len(result.TransitiveDeps) > 0 {
		result.Recommendations = append(result.Recommendations,
			fmt.Sprintf("Run tests for %d transitively affected primitives", len(result.TransitiveDeps)),
		)
	}

	return result
}

// detectCycles uses DFS to find cycles in the graph.
func (g *Graph) detectCycles() {
	visited := make(map[string]int) // 0=unvisited, 1=in-progress, 2=done
	var path []string

	var dfs func(node string) bool
	dfs = func(node string) bool {
		visited[node] = 1
		path = append(path, node)

		for _, edge := range g.AdjList[node] {
			if edge.Type != EdgeRequires {
				continue // Only check cycles in requires edges
			}
			switch visited[edge.To] {
			case 1:
				// Found cycle
				cycleStart := -1
				for i, n := range path {
					if n == edge.To {
						cycleStart = i
						break
					}
				}
				if cycleStart >= 0 {
					cycle := make([]string, len(path)-cycleStart)
					copy(cycle, path[cycleStart:])
					g.Cycles = append(g.Cycles, cycle)
					g.HasCycle = true
				}
				return true
			case 0:
				if dfs(edge.To) {
					return true
				}
			}
		}

		path = path[:len(path)-1]
		visited[node] = 2
		return false
	}

	for id := range g.Nodes {
		if visited[id] == 0 {
			dfs(id)
		}
	}
}

// TopologicalSort returns nodes in topological order, if no cycles exist.
func (g *Graph) TopologicalSort() ([]string, error) {
	if g.HasCycle {
		return nil, fmt.Errorf("graph has cycles, topological sort not possible")
	}

	inDegree := make(map[string]int)
	for id := range g.Nodes {
		inDegree[id] = 0
	}
	for _, edge := range g.Edges {
		if edge.Type == EdgeRequires {
			inDegree[edge.To]++
		}
	}

	var queue []string
	for id, deg := range inDegree {
		if deg == 0 {
			queue = append(queue, id)
		}
	}
	sort.Strings(queue)

	var sorted []string
	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		sorted = append(sorted, node)

		for _, edge := range g.AdjList[node] {
			if edge.Type == EdgeRequires {
				inDegree[edge.To]--
				if inDegree[edge.To] == 0 {
					queue = append(queue, edge.To)
				}
			}
		}
	}

	return sorted, nil
}

// ExportDOT exports the graph in Graphviz DOT format.
func (g *Graph) ExportDOT() string {
	var sb strings.Builder
	sb.WriteString("digraph PrimitiveDependencies {\n")
	sb.WriteString("  rankdir=LR;\n")
	sb.WriteString("  node [shape=box, style=rounded, fontname=\"Helvetica\"];\n")
	sb.WriteString("  edge [fontname=\"Helvetica\", fontsize=10];\n\n")

	// Group nodes by kind
	kinds := make(map[string][]string)
	for _, node := range g.Nodes {
		kinds[node.Kind] = append(kinds[node.Kind], node.ID)
	}

	kindColors := map[string]string{
		"ui":          "#e3f2fd",
		"layout":      "#f3e5f5",
		"data_source": "#e8f5e9",
		"logic":       "#fff3e0",
		"composite":   "#fce4ec",
	}

	for kind, ids := range kinds {
		sort.Strings(ids)
		color := kindColors[kind]
		if color == "" {
			color = "#f5f5f5"
		}
		sb.WriteString(fmt.Sprintf("  subgraph cluster_%s {\n", kind))
		sb.WriteString(fmt.Sprintf("    label=\"%s\";\n", kind))
		sb.WriteString(fmt.Sprintf("    style=filled;\n    color=\"%s\";\n", color))
		for _, id := range ids {
			sb.WriteString(fmt.Sprintf("    \"%s\";\n", id))
		}
		sb.WriteString("  }\n\n")
	}

	// Edges
	edgeStyles := map[EdgeType]string{
		EdgeCanContain: "color=\"#1565c0\", label=\"contains\"",
		EdgeAllowedIn:  "color=\"#7b1fa2\", style=dashed, label=\"allowed_in\"",
		EdgeRequires:   "color=\"#c62828\", style=bold, label=\"requires\"",
	}

	for _, edge := range g.Edges {
		style := edgeStyles[edge.Type]
		sb.WriteString(fmt.Sprintf("  \"%s\" -> \"%s\" [%s];\n", edge.From, edge.To, style))
	}

	sb.WriteString("}\n")
	return sb.String()
}

// ExportHTML generates an interactive HTML viewer for the dependency graph.
func (g *Graph) ExportHTML() string {
	var sb strings.Builder
	sb.WriteString(`<!DOCTYPE html>
<html><head><title>Primitive Dependency Graph</title>
<style>
body { font-family: sans-serif; background: #1a1a2e; color: #e0e0e0; padding: 20px; }
.node { display: inline-block; padding: 8px 16px; margin: 4px; border: 2px solid #333; border-radius: 8px; cursor: pointer; }
.node:hover { border-color: #e94560; }
.edge-list { margin-top: 20px; }
.edge { padding: 4px 8px; margin: 2px 0; background: #222; border-radius: 4px; font-size: 13px; }
h2 { color: #e94560; }
.stats { display: flex; gap: 20px; margin-bottom: 20px; }
.stat { background: #222; padding: 12px; border-radius: 8px; }
.stat-value { font-size: 24px; font-weight: bold; color: #e94560; }
</style></head><body>
<h1>🔗 Primitive Dependency Graph</h1>
<div class="stats">
`)
	sb.WriteString(fmt.Sprintf(`<div class="stat"><div class="stat-value">%d</div>Nodes</div>`, len(g.Nodes)))
	sb.WriteString(fmt.Sprintf(`<div class="stat"><div class="stat-value">%d</div>Edges</div>`, len(g.Edges)))
	if g.HasCycle {
		sb.WriteString(fmt.Sprintf(`<div class="stat"><div class="stat-value">%d</div>Cycles ⚠</div>`, len(g.Cycles)))
	}
	sb.WriteString("</div>\n<h2>Nodes</h2>\n")

	for _, node := range g.Nodes {
		sb.WriteString(fmt.Sprintf(`<span class="node" title="Kind: %s, In: %d, Out: %d">%s</span>`,
			node.Kind, node.InDegree, node.OutDegree, node.ID))
	}

	sb.WriteString("\n<h2>Edges</h2>\n<div class=\"edge-list\">\n")
	for _, edge := range g.Edges {
		sb.WriteString(fmt.Sprintf(`<div class="edge">%s → %s <em>(%s)</em></div>`, edge.From, edge.To, edge.Type))
	}
	sb.WriteString("</div>\n</body></html>")
	return sb.String()
}

func matchesPattern(id, pattern string) bool {
	if pattern == "*" {
		return true
	}
	if strings.HasSuffix(pattern, "*") {
		return strings.HasPrefix(id, strings.TrimSuffix(pattern, "*"))
	}
	return id == pattern
}
