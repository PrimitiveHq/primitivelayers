"""Composition validator - validates composition trees against registered primitives."""

from __future__ import annotations

import fnmatch
import uuid
from typing import Optional

from primitivelayers.types import (
    Primitive,
    CompositionTree,
    PrimitiveInstance,
    ChildAssignment,
    ValidationResult,
    ValidationError,
    ValidationWarning,
)


class Validator:
    """Validates composition trees against registered primitives."""

    def __init__(self, primitives: list[Primitive], max_depth: int = 10, max_primitives: int = 100) -> None:
        self._registry: dict[str, Primitive] = {p.id: p for p in primitives}
        self._max_depth = max_depth
        self._max_primitives = max_primitives

    def validate(self, tree: CompositionTree) -> ValidationResult:
        """Validate a composition tree against registered primitives."""
        errors: list[ValidationError] = []
        warnings: list[ValidationWarning] = []
        resolved: dict[str, str] = {}

        # Stage 1: Resolve primitives
        count = [0]
        self._resolve_root(tree.root, errors, resolved, count, 0)

        if errors:
            return ValidationResult(valid=False, errors=errors, warnings=warnings, resolved_versions=resolved)

        # Stage 2: Check constraints
        self._check_root_constraints(tree.root, errors, warnings, [])

        if errors:
            return ValidationResult(valid=False, errors=errors, warnings=warnings, resolved_versions=resolved)

        # Stage 3: Check data pipes
        instance_ids = self._collect_instance_ids(tree.root)
        for i, pipe in enumerate(tree.data_pipes):
            path = f"data_pipes[{i}]"
            if pipe.from_endpoint.instance_id not in instance_ids:
                errors.append(ValidationError(
                    code="INVALID_PIPE",
                    message=f"source instance '{pipe.from_endpoint.instance_id}' not found",
                    path=path,
                ))
            if pipe.to_endpoint.instance_id not in instance_ids:
                errors.append(ValidationError(
                    code="INVALID_PIPE",
                    message=f"target instance '{pipe.to_endpoint.instance_id}' not found",
                    path=path,
                ))

        comp_id = str(uuid.uuid4())[:8] if not errors else ""

        return ValidationResult(
            valid=len(errors) == 0,
            errors=errors,
            warnings=warnings,
            resolved_versions=resolved,
            composition_id=comp_id,
        )

    def _resolve_root(
        self,
        inst: PrimitiveInstance,
        errors: list[ValidationError],
        resolved: dict[str, str],
        count: list[int],
        depth: int,
    ) -> None:
        count[0] += 1
        if count[0] > self._max_primitives:
            errors.append(ValidationError(
                code="MAX_PRIMITIVES_EXCEEDED",
                message=f"composition exceeds maximum of {self._max_primitives} primitives",
                path="root",
            ))
            return

        if depth > self._max_depth:
            errors.append(ValidationError(
                code="MAX_DEPTH_EXCEEDED",
                message=f"composition exceeds maximum depth of {self._max_depth}",
                path="root",
            ))
            return

        prim = self._registry.get(inst.primitive)
        if prim is None:
            errors.append(ValidationError(
                code="UNKNOWN_PRIMITIVE",
                message=f"primitive '{inst.primitive}' is not registered",
                path="root",
                suggestions=list(self._registry.keys()),
            ))
            return

        resolved[inst.primitive] = prim.version
        if not inst.instance_id:
            inst.instance_id = f"{inst.primitive}_{uuid.uuid4().hex[:8]}"

        for i, child in enumerate(inst.children):
            self._resolve_child(child, errors, resolved, count, depth + 1, f"root.children[{i}]")

    def _resolve_child(
        self,
        child: ChildAssignment,
        errors: list[ValidationError],
        resolved: dict[str, str],
        count: list[int],
        depth: int,
        path: str,
    ) -> None:
        count[0] += 1
        if count[0] > self._max_primitives:
            errors.append(ValidationError(
                code="MAX_PRIMITIVES_EXCEEDED",
                message=f"composition exceeds maximum of {self._max_primitives} primitives",
                path=path,
            ))
            return

        if depth > self._max_depth:
            errors.append(ValidationError(
                code="MAX_DEPTH_EXCEEDED",
                message=f"composition exceeds maximum depth of {self._max_depth}",
                path=path,
            ))
            return

        prim = self._registry.get(child.primitive)
        if prim is None:
            errors.append(ValidationError(
                code="UNKNOWN_PRIMITIVE",
                message=f"primitive '{child.primitive}' is not registered",
                path=path,
                suggestions=list(self._registry.keys()),
            ))
            return

        resolved[child.primitive] = prim.version
        if not child.instance_id:
            child.instance_id = f"{child.primitive}_{uuid.uuid4().hex[:8]}"

        for i, grandchild in enumerate(child.children):
            self._resolve_child(grandchild, errors, resolved, count, depth + 1, f"{path}.children[{i}]")

    def _check_root_constraints(
        self,
        inst: PrimitiveInstance,
        errors: list[ValidationError],
        warnings: list[ValidationWarning],
        ancestors: list[str],
    ) -> None:
        prim = self._registry.get(inst.primitive)
        if prim is None:
            return

        for i, child in enumerate(inst.children):
            path = f"root.children[{i}]"
            self._check_child_constraints(child, prim, errors, warnings, [inst.primitive], path)

    def _check_child_constraints(
        self,
        child: ChildAssignment,
        parent_prim: Primitive,
        errors: list[ValidationError],
        warnings: list[ValidationWarning],
        ancestors: list[str],
        path: str,
    ) -> None:
        child_prim = self._registry.get(child.primitive)
        if child_prim is None:
            return

        # Check can_contain
        if parent_prim.constraints and parent_prim.constraints.can_contain:
            if not self._matches_any(child.primitive, parent_prim.constraints.can_contain):
                errors.append(ValidationError(
                    code="CONSTRAINT_VIOLATION",
                    message=f"'{parent_prim.id}' cannot contain '{child.primitive}'",
                    path=path,
                ))

        # Check allowed_in
        if child_prim.constraints and child_prim.constraints.allowed_in:
            if not self._matches_any(parent_prim.id, child_prim.constraints.allowed_in):
                errors.append(ValidationError(
                    code="CONSTRAINT_VIOLATION",
                    message=f"'{child.primitive}' is not allowed in '{parent_prim.id}'",
                    path=path,
                ))

        # Check conflicts_with
        if child_prim.constraints and child_prim.constraints.conflicts_with:
            for conflict in child_prim.constraints.conflicts_with:
                if conflict in ancestors:
                    errors.append(ValidationError(
                        code="CONFLICT",
                        message=f"'{child.primitive}' conflicts with '{conflict}'",
                        path=path,
                    ))

        # Recurse into children
        for i, grandchild in enumerate(child.children):
            self._check_child_constraints(
                grandchild,
                child_prim,
                errors,
                warnings,
                ancestors + [child.primitive],
                f"{path}.children[{i}]",
            )

    def _matches_any(self, value: str, patterns: list[str]) -> bool:
        for pattern in patterns:
            if fnmatch.fnmatch(value, pattern):
                return True
        return False

    def _collect_instance_ids(self, inst: PrimitiveInstance) -> set[str]:
        ids: set[str] = set()
        if inst.instance_id:
            ids.add(inst.instance_id)
        for child in inst.children:
            ids.update(self._collect_child_ids(child))
        return ids

    def _collect_child_ids(self, child: ChildAssignment) -> set[str]:
        ids: set[str] = set()
        if child.instance_id:
            ids.add(child.instance_id)
        for c in child.children:
            ids.update(self._collect_child_ids(c))
        return ids


def create_validator(
    primitives: list[Primitive],
    max_depth: int = 10,
    max_primitives: int = 100,
) -> Validator:
    """Create a new composition validator.

    Args:
        primitives: List of primitive definitions to validate against.
        max_depth: Maximum allowed composition depth.
        max_primitives: Maximum allowed primitives per composition.
    """
    return Validator(primitives, max_depth, max_primitives)
