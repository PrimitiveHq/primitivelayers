"""Schema builder for defining primitive configuration schemas."""

from __future__ import annotations

from typing import Any, Optional


class SchemaBuilder:
    """Base schema builder with fluent API."""

    def __init__(self, schema_type: str) -> None:
        self._schema: dict[str, Any] = {"type": schema_type}

    def describe(self, description: str) -> SchemaBuilder:
        self._schema["description"] = description
        return self

    def required(self) -> SchemaBuilder:
        self._schema["_required"] = True
        return self

    def default(self, value: Any) -> SchemaBuilder:
        self._schema["default"] = value
        return self

    def is_required(self) -> bool:
        return self._schema.get("_required", False)

    def to_json(self) -> dict[str, Any]:
        result = {k: v for k, v in self._schema.items() if not k.startswith("_")}
        return result


class StringSchemaBuilder(SchemaBuilder):
    """Builder for string schemas."""

    def __init__(self) -> None:
        super().__init__("string")

    def max_length(self, length: int) -> StringSchemaBuilder:
        self._schema["maxLength"] = length
        return self

    def min_length(self, length: int) -> StringSchemaBuilder:
        self._schema["minLength"] = length
        return self

    def pattern(self, pattern: str) -> StringSchemaBuilder:
        self._schema["pattern"] = pattern
        return self

    def required(self) -> StringSchemaBuilder:
        super().required()
        return self

    def describe(self, description: str) -> StringSchemaBuilder:
        super().describe(description)
        return self

    def default(self, value: str) -> StringSchemaBuilder:
        super().default(value)
        return self


class NumberSchemaBuilder(SchemaBuilder):
    """Builder for number schemas."""

    def __init__(self) -> None:
        super().__init__("number")

    def min(self, value: float) -> NumberSchemaBuilder:
        self._schema["minimum"] = value
        return self

    def max(self, value: float) -> NumberSchemaBuilder:
        self._schema["maximum"] = value
        return self

    def integer(self) -> NumberSchemaBuilder:
        self._schema["type"] = "integer"
        return self

    def required(self) -> NumberSchemaBuilder:
        super().required()
        return self

    def describe(self, description: str) -> NumberSchemaBuilder:
        super().describe(description)
        return self

    def default(self, value: float) -> NumberSchemaBuilder:
        super().default(value)
        return self


class BooleanSchemaBuilder(SchemaBuilder):
    """Builder for boolean schemas."""

    def __init__(self) -> None:
        super().__init__("boolean")

    def required(self) -> BooleanSchemaBuilder:
        super().required()
        return self

    def describe(self, description: str) -> BooleanSchemaBuilder:
        super().describe(description)
        return self

    def default(self, value: bool) -> BooleanSchemaBuilder:
        super().default(value)
        return self


class ObjectSchemaBuilder(SchemaBuilder):
    """Builder for object schemas."""

    def __init__(self, properties: dict[str, SchemaBuilder]) -> None:
        super().__init__("object")
        self._properties = properties

    def required(self) -> ObjectSchemaBuilder:
        super().required()
        return self

    def describe(self, description: str) -> ObjectSchemaBuilder:
        super().describe(description)
        return self

    def to_json(self) -> dict[str, Any]:
        result = super().to_json()
        props: dict[str, Any] = {}
        required_fields: list[str] = []

        for name, builder in self._properties.items():
            props[name] = builder.to_json()
            if builder.is_required():
                required_fields.append(name)

        result["properties"] = props
        if required_fields:
            result["required"] = required_fields
        return result


class ArraySchemaBuilder(SchemaBuilder):
    """Builder for array schemas."""

    def __init__(self, items: Optional[SchemaBuilder] = None) -> None:
        super().__init__("array")
        self._items = items

    def min_items(self, count: int) -> ArraySchemaBuilder:
        self._schema["minItems"] = count
        return self

    def max_items(self, count: int) -> ArraySchemaBuilder:
        self._schema["maxItems"] = count
        return self

    def required(self) -> ArraySchemaBuilder:
        super().required()
        return self

    def describe(self, description: str) -> ArraySchemaBuilder:
        super().describe(description)
        return self

    def to_json(self) -> dict[str, Any]:
        result = super().to_json()
        if self._items:
            result["items"] = self._items.to_json()
        return result


class EnumSchemaBuilder(SchemaBuilder):
    """Builder for enum schemas."""

    def __init__(self, values: list[Any]) -> None:
        super().__init__("string")
        self._schema["enum"] = values

    def required(self) -> EnumSchemaBuilder:
        super().required()
        return self

    def describe(self, description: str) -> EnumSchemaBuilder:
        super().describe(description)
        return self


class Schema:
    """Factory for creating schema builders."""

    @staticmethod
    def string() -> StringSchemaBuilder:
        return StringSchemaBuilder()

    @staticmethod
    def number() -> NumberSchemaBuilder:
        return NumberSchemaBuilder()

    @staticmethod
    def integer() -> NumberSchemaBuilder:
        return NumberSchemaBuilder().integer()

    @staticmethod
    def boolean() -> BooleanSchemaBuilder:
        return BooleanSchemaBuilder()

    @staticmethod
    def enum(values: list[Any]) -> EnumSchemaBuilder:
        return EnumSchemaBuilder(values)

    @staticmethod
    def object(properties: dict[str, SchemaBuilder]) -> ObjectSchemaBuilder:
        return ObjectSchemaBuilder(properties)

    @staticmethod
    def array(items: Optional[SchemaBuilder] = None) -> ArraySchemaBuilder:
        return ArraySchemaBuilder(items)

    @staticmethod
    def date_time() -> StringSchemaBuilder:
        builder = StringSchemaBuilder()
        builder._schema["format"] = "date-time"
        return builder
