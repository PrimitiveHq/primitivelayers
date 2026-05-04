package compose

// Error code constants used in validation responses.
const (
	ErrUnknownPrimitive      = "UNKNOWN_PRIMITIVE"
	ErrMissingPrimitive      = "MISSING_PRIMITIVE"
	ErrMaxDepthExceeded      = "MAX_DEPTH_EXCEEDED"
	ErrMaxPrimitivesExceeded = "MAX_PRIMITIVES_EXCEEDED"
	ErrMaxInstancesExceeded  = "MAX_INSTANCES_EXCEEDED"
	ErrConstraintViolation   = "CONSTRAINT_VIOLATION"
	ErrConflict              = "CONFLICT"
	ErrInvalidPipe           = "INVALID_PIPE"
	ErrInvalidPort           = "INVALID_PORT"
	ErrInvalidTransformType  = "INVALID_TRANSFORM_TYPE"
	ErrExpressionTooLong     = "EXPRESSION_TOO_LONG"
	ErrCancelled             = "CANCELLED"
	ErrDeprecatedPrimitive   = "DEPRECATED_PRIMITIVE"
	ErrSunsetPrimitive       = "SUNSET_PRIMITIVE"
)

// CompositionTree represents a full composition
type CompositionTree struct {
	Root      PrimitiveInstance    `json:"root"`
	DataPipes []DataPipe          `json:"data_pipes,omitempty"`
	Metadata  *CompositionMetadata `json:"metadata,omitempty"`
}

// PrimitiveInstance is an instance of a primitive in a composition
type PrimitiveInstance struct {
	Primitive  string                 `json:"primitive"`
	Version    string                 `json:"version,omitempty"`
	Config     map[string]interface{} `json:"config,omitempty"`
	Children   []ChildAssignment      `json:"children,omitempty"`
	InstanceID string                 `json:"instance_id,omitempty"`
}

// ChildAssignment places a primitive instance in a slot
type ChildAssignment struct {
	Slot       string                 `json:"slot"`
	Primitive  string                 `json:"primitive"`
	Version    string                 `json:"version,omitempty"`
	Config     map[string]interface{} `json:"config,omitempty"`
	Children   []ChildAssignment      `json:"children,omitempty"`
	InstanceID string                 `json:"instance_id,omitempty"`
}

// DataPipe connects output of one primitive to input of another
type DataPipe struct {
	From      PipeEndpoint   `json:"from"`
	To        PipeEndpoint   `json:"to"`
	Transform *PipeTransform `json:"transform,omitempty"`
}

// PipeEndpoint identifies a port on a specific primitive instance.
type PipeEndpoint struct {
	InstanceID string `json:"instance_id"`
	Port       string `json:"port"`
}

// PipeTransform describes an optional transformation applied to piped data.
type PipeTransform struct {
	Type       string `json:"type"`
	Expression string `json:"expression"`
}

// CompositionMetadata holds optional metadata about a composition
type CompositionMetadata struct {
	Name        string   `json:"name,omitempty"`
	Description string   `json:"description,omitempty"`
	CreatedBy   string   `json:"created_by,omitempty"`
	Tags        []string `json:"tags,omitempty"`
}

// ValidateRequest is the API request for composition validation
type ValidateRequest struct {
	Composition CompositionTree  `json:"composition"`
	Options     *ValidateOptions `json:"options,omitempty"`
}

// ValidateOptions controls optional validation behaviour.
type ValidateOptions struct {
	Strict          bool `json:"strict,omitempty"`
	CheckDataTypes  bool `json:"check_data_types,omitempty"`
	ResolveVersions bool `json:"resolve_versions,omitempty"`
}

// ValidateResponse is the API response for validation
type ValidateResponse struct {
	Valid            bool                `json:"valid"`
	Errors           []ValidationError   `json:"errors"`
	Warnings         []ValidationWarning `json:"warnings"`
	ResolvedVersions map[string]string   `json:"resolved_versions,omitempty"`
	CompositionID    string              `json:"composition_id,omitempty"`
	Score            *ScoreInfo          `json:"score,omitempty"`
}

// ScoreInfo holds composition complexity score when included in validation.
type ScoreInfo struct {
	Overall float64 `json:"overall"`
	Rating  string  `json:"rating"`
}

// ValidationError describes a blocking validation failure.
type ValidationError struct {
	Code       string `json:"code"`
	Path       string `json:"path"`
	Message    string `json:"message"`
	Primitive  string `json:"primitive,omitempty"`
	Constraint string `json:"constraint,omitempty"`
	Suggestion string `json:"suggestion,omitempty"`
}

// ValidationWarning describes a non-blocking validation concern.
type ValidationWarning struct {
	Code     string `json:"code"`
	Path     string `json:"path"`
	Message  string `json:"message"`
	Severity string `json:"severity,omitempty"`
}
