"""Core types for PrimitiveLayers, ported from pkg/primitives/types.go."""

from __future__ import annotations

from enum import Enum
from typing import Any, Optional

from pydantic import BaseModel, Field


class PrimitiveKind(str, Enum):
    """Categorizes primitives by their role."""

    UI = "ui"
    LAYOUT = "layout"
    DATA_SOURCE = "data_source"
    LOGIC = "logic"
    COMPOSITE = "composite"


class Intent(BaseModel):
    """Describes the purpose of a primitive."""

    primary: str
    description: str = ""
    categories: list[str] = Field(default_factory=list)
    capabilities: list[str] = Field(default_factory=list)
    examples: list[str] = Field(default_factory=list)


class Port(BaseModel):
    """Data input or output on a primitive."""

    name: str
    direction: str  # "input" or "output"
    type_schema: dict[str, Any] = Field(default_factory=dict, alias="type")
    required: bool = False
    description: str = ""


class SlotDeclaration(BaseModel):
    """Named insertion point for child primitives."""

    name: str
    description: str = ""
    accepts: list[str] = Field(default_factory=list)
    min: int = 0
    max: Optional[int] = None


class RequiresConstraint(BaseModel):
    """Specifies a required primitive dependency."""

    primitive: str
    relationship: str = "ancestor"  # "ancestor" or "anywhere"


class CompositionConstraints(BaseModel):
    """Rules governing how a primitive can be composed."""

    can_contain: list[str] = Field(default_factory=list)
    allowed_in: list[str] = Field(default_factory=list)
    requires: list[RequiresConstraint] = Field(default_factory=list)
    conflicts_with: list[str] = Field(default_factory=list)
    max_instances: int = 0
    min_children: int = 0
    max_children: int = 0


class PrimitiveSchema(BaseModel):
    """Schema definition for a primitive's configuration and ports."""

    config: Optional[dict[str, Any]] = None
    slots: list[SlotDeclaration] = Field(default_factory=list)
    input_ports: list[Port] = Field(default_factory=list)
    output_ports: list[Port] = Field(default_factory=list)
    events: list[str] = Field(default_factory=list)


class PrimitiveMetadata(BaseModel):
    """Additional metadata for a primitive."""

    display_name: str = ""
    description: str = ""
    tags: list[str] = Field(default_factory=list)
    author: str = ""
    deprecated: bool = False
    icon: str = ""


class Primitive(BaseModel):
    """A registered composable building block."""

    id: str
    version: str
    kind: PrimitiveKind
    intent: Intent
    schema_def: PrimitiveSchema = Field(default_factory=PrimitiveSchema, alias="schema")
    constraints: Optional[CompositionConstraints] = None
    metadata: Optional[PrimitiveMetadata] = None

    model_config = {"populate_by_name": True}

    def validate_definition(self) -> list[ValidationError]:
        """Validate the primitive definition, returning any errors."""
        errors: list[ValidationError] = []
        if not self.id:
            errors.append(ValidationError(code="MISSING_ID", message="primitive id is required", path="id"))
        if not self.version:
            errors.append(ValidationError(code="MISSING_VERSION", message="version is required", path="version"))
        if not self.intent.primary:
            errors.append(ValidationError(code="MISSING_INTENT", message="intent.primary is required", path="intent.primary"))
        return errors


# Composition types


class PrimitiveInstance(BaseModel):
    """An instance of a primitive in a composition tree."""

    primitive: str
    version: str = ""
    config: dict[str, Any] = Field(default_factory=dict)
    children: list[ChildAssignment] = Field(default_factory=list)
    instance_id: str = ""


class ChildAssignment(BaseModel):
    """Places a primitive instance in a parent's slot."""

    slot: str = "default"
    primitive: str = ""
    version: str = ""
    config: dict[str, Any] = Field(default_factory=dict)
    children: list[ChildAssignment] = Field(default_factory=list)
    instance_id: str = ""


class PipeEndpoint(BaseModel):
    """Identifies a port on a specific primitive instance."""

    instance_id: str
    port: str


class PipeTransform(BaseModel):
    """Optional transformation applied to piped data."""

    type: str  # "jmespath", "jsonpath", "identity"
    expression: str = ""


class DataPipe(BaseModel):
    """Connects output of one primitive to input of another."""

    from_endpoint: PipeEndpoint = Field(alias="from")
    to_endpoint: PipeEndpoint = Field(alias="to")
    transform: Optional[PipeTransform] = None

    model_config = {"populate_by_name": True}


class CompositionMetadata(BaseModel):
    """Metadata for a composition."""

    name: str = ""
    description: str = ""
    creator: str = ""
    tags: list[str] = Field(default_factory=list)


class CompositionTree(BaseModel):
    """A full composition tree."""

    root: PrimitiveInstance
    data_pipes: list[DataPipe] = Field(default_factory=list)
    metadata: Optional[CompositionMetadata] = None


class ValidationError(BaseModel):
    """A validation error."""

    code: str
    message: str
    path: str = ""
    suggestions: list[str] = Field(default_factory=list)


class ValidationWarning(BaseModel):
    """A validation warning."""

    code: str
    message: str
    path: str = ""


class ValidationResult(BaseModel):
    """Result of validating a composition."""

    valid: bool
    errors: list[ValidationError] = Field(default_factory=list)
    warnings: list[ValidationWarning] = Field(default_factory=list)
    resolved_versions: dict[str, str] = Field(default_factory=dict)
    composition_id: str = ""


# Allow forward references
PrimitiveInstance.model_rebuild()
ChildAssignment.model_rebuild()
