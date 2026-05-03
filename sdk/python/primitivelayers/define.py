"""define_primitive() function for creating primitive definitions."""

from __future__ import annotations

from typing import Any, Optional

from primitivelayers.types import (
    Primitive,
    PrimitiveKind,
    Intent,
    PrimitiveSchema,
    CompositionConstraints,
    PrimitiveMetadata,
)


def define_primitive(
    id: str,
    version: str,
    kind: str | PrimitiveKind,
    intent: Intent,
    schema: Optional[dict[str, Any]] = None,
    constraints: Optional[CompositionConstraints] = None,
    metadata: Optional[dict[str, Any]] = None,
) -> Primitive:
    """Create a validated primitive definition.

    Args:
        id: Unique identifier for the primitive.
        version: Semantic version string.
        kind: Primitive kind (ui, layout, data_source, logic, composite).
        intent: Purpose descriptor.
        schema: Schema definition dict with config, slots, ports, events.
        constraints: Composition constraints.
        metadata: Additional metadata (display_name, tags, author, etc.).

    Returns:
        A validated Primitive instance.
    """
    if isinstance(kind, str):
        kind = PrimitiveKind(kind)

    schema_obj = PrimitiveSchema()
    if schema:
        schema_obj = PrimitiveSchema(
            config=schema.get("config"),
            slots=schema.get("slots", []),
            input_ports=schema.get("input_ports", []),
            output_ports=schema.get("output_ports", []),
            events=schema.get("events", []),
        )

    meta = None
    if metadata:
        meta = PrimitiveMetadata(**metadata)

    return Primitive(
        id=id,
        version=version,
        kind=kind,
        intent=intent,
        schema=schema_obj,
        constraints=constraints,
        metadata=meta,
    )
