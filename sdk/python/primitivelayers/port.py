"""Port builder for defining primitive data ports."""

from __future__ import annotations

from typing import Any

from primitivelayers.types import Port as PortModel


class PortBuilder:
    """Fluent builder for port definitions."""

    def __init__(self, name: str, direction: str, type_schema: dict[str, Any]) -> None:
        self._name = name
        self._direction = direction
        self._type_schema = type_schema
        self._required = False
        self._description = ""

    def required(self) -> PortBuilder:
        self._required = True
        return self

    def optional(self) -> PortBuilder:
        self._required = False
        return self

    def describe(self, description: str) -> PortBuilder:
        self._description = description
        return self

    def build(self) -> PortModel:
        return PortModel(
            name=self._name,
            direction=self._direction,
            type_schema=self._type_schema,
            required=self._required,
            description=self._description,
        )


class Port:
    """Factory for creating port builders."""

    @staticmethod
    def input(name: str, type_schema: dict[str, Any] | None = None) -> PortBuilder:
        return PortBuilder(name, "input", type_schema or {})

    @staticmethod
    def output(name: str, type_schema: dict[str, Any] | None = None) -> PortBuilder:
        return PortBuilder(name, "output", type_schema or {})
