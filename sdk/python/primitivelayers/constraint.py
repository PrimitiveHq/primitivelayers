"""Constraint builder for defining composition constraints."""

from __future__ import annotations

from primitivelayers.types import CompositionConstraints, RequiresConstraint


class ConstraintBuilder:
    """Fluent builder for composition constraints."""

    def __init__(self) -> None:
        self._can_contain: list[str] = []
        self._allowed_in: list[str] = []
        self._requires: list[RequiresConstraint] = []
        self._conflicts_with: list[str] = []
        self._max_instances: int = 0
        self._min_children: int = 0
        self._max_children: int = 0

    def can_contain(self, *patterns: str) -> ConstraintBuilder:
        self._can_contain.extend(patterns)
        return self

    def allowed_in(self, *patterns: str) -> ConstraintBuilder:
        self._allowed_in.extend(patterns)
        return self

    def requires(self, primitive_id: str, relationship: str = "ancestor") -> ConstraintBuilder:
        self._requires.append(RequiresConstraint(primitive=primitive_id, relationship=relationship))
        return self

    def conflicts_with(self, *ids: str) -> ConstraintBuilder:
        self._conflicts_with.extend(ids)
        return self

    def max_instances(self, n: int) -> ConstraintBuilder:
        self._max_instances = n
        return self

    def min_children(self, n: int) -> ConstraintBuilder:
        self._min_children = n
        return self

    def max_children(self, n: int) -> ConstraintBuilder:
        self._max_children = n
        return self

    def build(self) -> CompositionConstraints:
        return CompositionConstraints(
            can_contain=self._can_contain,
            allowed_in=self._allowed_in,
            requires=self._requires,
            conflicts_with=self._conflicts_with,
            max_instances=self._max_instances,
            min_children=self._min_children,
            max_children=self._max_children,
        )


class Constraint:
    """Factory for creating constraint builders."""

    @staticmethod
    def builder() -> ConstraintBuilder:
        return ConstraintBuilder()
