// Package comptesting implements a composition testing framework that validates
// compositions against assertion-based test definitions (.pltest.json),
// with TAP/JUnit output and parallel execution support.
package comptesting

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
)

// TestSuite represents a collection of composition tests from a .pltest.json file.
type TestSuite struct {
	Name        string     `json:"name"`
	Description string     `json:"description,omitempty"`
	Composition string     `json:"composition"`
	Setup       *TestSetup `json:"setup,omitempty"`
	Tests       []TestCase `json:"tests"`
}

// TestSetup defines setup configuration for the test suite.
type TestSetup struct {
	PrimitivesDir string                 `json:"primitives_dir,omitempty"`
	Config        map[string]interface{} `json:"config,omitempty"`
}

// TestCase defines a single test assertion.
type TestCase struct {
	Name        string       `json:"name"`
	Description string       `json:"description,omitempty"`
	Assert      []Assertion  `json:"assert"`
	Skip        bool         `json:"skip,omitempty"`
	SkipReason  string       `json:"skip_reason,omitempty"`
}

// Assertion defines a single assertion to check.
type Assertion struct {
	Type     string      `json:"type"`
	Path     string      `json:"path,omitempty"`
	Expected interface{} `json:"expected,omitempty"`
	Operator string      `json:"operator,omitempty"`
	Message  string      `json:"message,omitempty"`
}

// Supported assertion types
const (
	AssertValid           = "valid"
	AssertInvalid         = "invalid"
	AssertErrorCode       = "error_code"
	AssertNoErrorCode     = "no_error_code"
	AssertPrimitiveExists = "primitive_exists"
	AssertMaxDepth        = "max_depth"
	AssertMaxPrimitives   = "max_primitives"
	AssertContains        = "contains"
	AssertNotContains     = "not_contains"
	AssertConfigEquals    = "config_equals"
)

// TestResult is the result of running a single test case.
type TestResult struct {
	Name     string        `json:"name"`
	Suite    string        `json:"suite"`
	Status   string        `json:"status"` // "pass", "fail", "skip", "error"
	Duration time.Duration `json:"duration"`
	Message  string        `json:"message,omitempty"`
	Errors   []string      `json:"errors,omitempty"`
}

// SuiteResult is the result of running a full test suite.
type SuiteResult struct {
	Name     string       `json:"name"`
	Results  []TestResult `json:"results"`
	Duration time.Duration `json:"duration"`
	Passed   int          `json:"passed"`
	Failed   int          `json:"failed"`
	Skipped  int          `json:"skipped"`
	Errored  int          `json:"errored"`
}

// Runner executes composition test suites.
type Runner struct {
	registry *primitives.Registry
	engine   *compose.Engine
	parallel bool
}

// NewRunner creates a new test runner.
func NewRunner(registry *primitives.Registry, engine *compose.Engine, parallel bool) *Runner {
	return &Runner{registry: registry, engine: engine, parallel: parallel}
}

// RunFile loads and executes a .pltest.json file.
func (r *Runner) RunFile(path string) (*SuiteResult, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read test file: %w", err)
	}

	var suite TestSuite
	if err := json.Unmarshal(data, &suite); err != nil {
		return nil, fmt.Errorf("failed to parse test file: %w", err)
	}

	if suite.Name == "" {
		suite.Name = filepath.Base(path)
	}

	return r.RunSuite(suite)
}

// RunSuite executes a test suite.
func (r *Runner) RunSuite(suite TestSuite) (*SuiteResult, error) {
	start := time.Now()

	// Load composition
	tree, err := loadComposition(suite.Composition)
	if err != nil {
		return nil, fmt.Errorf("failed to load composition %s: %w", suite.Composition, err)
	}

	// Validate the composition to get results for assertions
	req := compose.ValidateRequest{Composition: *tree}
	validationResult := r.engine.Validate(context.Background(), req)

	result := &SuiteResult{Name: suite.Name}

	if r.parallel {
		var mu sync.Mutex
		var wg sync.WaitGroup
		for _, tc := range suite.Tests {
			wg.Add(1)
			go func(tc TestCase) {
				defer wg.Done()
				tr := r.runTestCase(tc, tree, &validationResult)
				mu.Lock()
				result.Results = append(result.Results, tr)
				mu.Unlock()
			}(tc)
		}
		wg.Wait()
	} else {
		for _, tc := range suite.Tests {
			tr := r.runTestCase(tc, tree, &validationResult)
			result.Results = append(result.Results, tr)
		}
	}

	for _, tr := range result.Results {
		switch tr.Status {
		case "pass":
			result.Passed++
		case "fail":
			result.Failed++
		case "skip":
			result.Skipped++
		case "error":
			result.Errored++
		}
	}

	result.Duration = time.Since(start)
	return result, nil
}

func (r *Runner) runTestCase(tc TestCase, tree *compose.CompositionTree, validation *compose.ValidateResponse) TestResult {
	start := time.Now()

	if tc.Skip {
		return TestResult{
			Name:    tc.Name,
			Status:  "skip",
			Message: tc.SkipReason,
		}
	}

	var errors []string
	for _, assertion := range tc.Assert {
		if err := checkAssertion(assertion, tree, validation); err != nil {
			msg := err.Error()
			if assertion.Message != "" {
				msg = assertion.Message + ": " + msg
			}
			errors = append(errors, msg)
		}
	}

	status := "pass"
	if len(errors) > 0 {
		status = "fail"
	}

	return TestResult{
		Name:     tc.Name,
		Status:   status,
		Duration: time.Since(start),
		Errors:   errors,
	}
}

func checkAssertion(a Assertion, tree *compose.CompositionTree, v *compose.ValidateResponse) error {
	switch a.Type {
	case AssertValid:
		if !v.Valid {
			errMsgs := make([]string, 0, len(v.Errors))
			for _, e := range v.Errors {
				errMsgs = append(errMsgs, e.Message)
			}
			return fmt.Errorf("expected valid composition, got %d errors: %s", len(v.Errors), strings.Join(errMsgs, "; "))
		}
	case AssertInvalid:
		if v.Valid {
			return fmt.Errorf("expected invalid composition, but it was valid")
		}
	case AssertErrorCode:
		code, _ := a.Expected.(string)
		found := false
		for _, e := range v.Errors {
			if e.Code == code {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("expected error code %q not found", code)
		}
	case AssertNoErrorCode:
		code, _ := a.Expected.(string)
		for _, e := range v.Errors {
			if e.Code == code {
				return fmt.Errorf("unexpected error code %q found", code)
			}
		}
	case AssertPrimitiveExists:
		primID, _ := a.Expected.(string)
		if !primitiveExistsInTree(tree, primID) {
			return fmt.Errorf("primitive %q not found in composition", primID)
		}
	case AssertMaxDepth:
		maxD, ok := a.Expected.(float64)
		if !ok {
			return fmt.Errorf("max_depth expected value must be a number")
		}
		depth := treeDepth(&tree.Root, 1)
		if depth > int(maxD) {
			return fmt.Errorf("tree depth %d exceeds max %d", depth, int(maxD))
		}
	case AssertMaxPrimitives:
		maxP, ok := a.Expected.(float64)
		if !ok {
			return fmt.Errorf("max_primitives expected value must be a number")
		}
		count := countPrimitives(&tree.Root)
		if count > int(maxP) {
			return fmt.Errorf("primitive count %d exceeds max %d", count, int(maxP))
		}
	case AssertContains:
		val, _ := a.Expected.(string)
		data, _ := json.Marshal(tree)
		if !strings.Contains(string(data), val) {
			return fmt.Errorf("composition does not contain %q", val)
		}
	case AssertNotContains:
		val, _ := a.Expected.(string)
		data, _ := json.Marshal(tree)
		if strings.Contains(string(data), val) {
			return fmt.Errorf("composition should not contain %q", val)
		}
	default:
		return fmt.Errorf("unknown assertion type: %s", a.Type)
	}
	return nil
}

func primitiveExistsInTree(tree *compose.CompositionTree, primID string) bool {
	if tree.Root.Primitive == primID {
		return true
	}
	for _, child := range tree.Root.Children {
		if primitiveExistsInChild(&child, primID) {
			return true
		}
	}
	return false
}

func primitiveExistsInChild(child *compose.ChildAssignment, primID string) bool {
	if child.Primitive == primID {
		return true
	}
	for i := range child.Children {
		if primitiveExistsInChild(&child.Children[i], primID) {
			return true
		}
	}
	return false
}

func treeDepth(node *compose.PrimitiveInstance, current int) int {
	max := current
	for _, child := range node.Children {
		d := childDepth(&child, current+1)
		if d > max {
			max = d
		}
	}
	return max
}

func childDepth(child *compose.ChildAssignment, current int) int {
	max := current
	for i := range child.Children {
		d := childDepth(&child.Children[i], current+1)
		if d > max {
			max = d
		}
	}
	return max
}

func countPrimitives(node *compose.PrimitiveInstance) int {
	count := 1
	for _, child := range node.Children {
		count += countChildPrimitives(&child)
	}
	return count
}

func countChildPrimitives(child *compose.ChildAssignment) int {
	count := 1
	for i := range child.Children {
		count += countChildPrimitives(&child.Children[i])
	}
	return count
}

func loadComposition(path string) (*compose.CompositionTree, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	// Try wrapped format first
	var wrapper struct {
		Composition compose.CompositionTree `json:"composition"`
	}
	if err := json.Unmarshal(data, &wrapper); err == nil && wrapper.Composition.Root.Primitive != "" {
		return &wrapper.Composition, nil
	}

	// Try direct format
	var tree compose.CompositionTree
	if err := json.Unmarshal(data, &tree); err != nil {
		return nil, fmt.Errorf("invalid composition JSON: %w", err)
	}
	return &tree, nil
}

// FormatTAP outputs results in TAP (Test Anything Protocol) format.
func FormatTAP(result *SuiteResult) string {
	var sb strings.Builder
	total := len(result.Results)
	sb.WriteString(fmt.Sprintf("TAP version 14\n1..%d\n", total))
	for i, r := range result.Results {
		switch r.Status {
		case "pass":
			sb.WriteString(fmt.Sprintf("ok %d - %s\n", i+1, r.Name))
		case "fail":
			sb.WriteString(fmt.Sprintf("not ok %d - %s\n", i+1, r.Name))
			for _, e := range r.Errors {
				sb.WriteString(fmt.Sprintf("  ---\n  message: %s\n  ...\n", e))
			}
		case "skip":
			sb.WriteString(fmt.Sprintf("ok %d - %s # SKIP %s\n", i+1, r.Name, r.Message))
		case "error":
			sb.WriteString(fmt.Sprintf("not ok %d - %s # ERROR %s\n", i+1, r.Name, r.Message))
		}
	}
	return sb.String()
}

// FormatJUnit outputs results in JUnit XML format.
func FormatJUnit(result *SuiteResult) string {
	var sb strings.Builder
	sb.WriteString("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n")
	sb.WriteString(fmt.Sprintf("<testsuite name=%q tests=\"%d\" failures=\"%d\" errors=\"%d\" skipped=\"%d\" time=\"%.3f\">\n",
		result.Name, len(result.Results), result.Failed, result.Errored, result.Skipped, result.Duration.Seconds()))
	for _, r := range result.Results {
		sb.WriteString(fmt.Sprintf("  <testcase name=%q time=\"%.3f\"", r.Name, r.Duration.Seconds()))
		switch r.Status {
		case "fail":
			sb.WriteString(">\n")
			for _, e := range r.Errors {
				sb.WriteString(fmt.Sprintf("    <failure message=%q/>\n", e))
			}
			sb.WriteString("  </testcase>\n")
		case "skip":
			sb.WriteString(">\n")
			sb.WriteString(fmt.Sprintf("    <skipped message=%q/>\n", r.Message))
			sb.WriteString("  </testcase>\n")
		case "error":
			sb.WriteString(">\n")
			sb.WriteString(fmt.Sprintf("    <error message=%q/>\n", r.Message))
			sb.WriteString("  </testcase>\n")
		default:
			sb.WriteString("/>\n")
		}
	}
	sb.WriteString("</testsuite>\n")
	return sb.String()
}
