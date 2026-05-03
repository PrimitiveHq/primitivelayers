"""PrimitiveLayers Python SDK - composable software primitives."""

from primitivelayers.types import (
    Primitive,
    PrimitiveKind,
    Intent as IntentModel,
    PrimitiveSchema,
    CompositionConstraints,
    Port as PortModel,
    SlotDeclaration,
    PrimitiveMetadata,
    CompositionTree,
    PrimitiveInstance,
    ChildAssignment,
    DataPipe,
    PipeEndpoint,
    PipeTransform,
    CompositionMetadata,
    ValidationResult,
    ValidationError,
)
from primitivelayers.define import define_primitive
from primitivelayers.schema import Schema
from primitivelayers.constraint import Constraint
from primitivelayers.intent import Intent
from primitivelayers.port import Port
from primitivelayers.validator import create_validator
from primitivelayers.client import PLClient

__version__ = "0.1.0"

__all__ = [
    "Primitive",
    "PrimitiveKind",
    "IntentModel",
    "PrimitiveSchema",
    "CompositionConstraints",
    "PortModel",
    "SlotDeclaration",
    "PrimitiveMetadata",
    "CompositionTree",
    "PrimitiveInstance",
    "ChildAssignment",
    "DataPipe",
    "PipeEndpoint",
    "PipeTransform",
    "CompositionMetadata",
    "ValidationResult",
    "ValidationError",
    "define_primitive",
    "Schema",
    "Constraint",
    "Intent",
    "Port",
    "create_validator",
    "PLClient",
]
