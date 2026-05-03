"""Tests for PrimitiveLayers Python SDK."""

import pytest

from primitivelayers import (
    define_primitive,
    Schema,
    Constraint,
    Intent,
    Port,
    create_validator,
)
from primitivelayers.types import (
    PrimitiveKind,
    CompositionTree,
    PrimitiveInstance,
    ChildAssignment,
    DataPipe,
    PipeEndpoint,
    CompositionMetadata,
)


class TestDefinePrimitive:
    def test_basic_definition(self):
        p = define_primitive(
            id="metric-card",
            version="1.0.0",
            kind="ui",
            intent=Intent.create(primary="display", description="Shows a metric"),
        )
        assert p.id == "metric-card"
        assert p.version == "1.0.0"
        assert p.kind == PrimitiveKind.UI
        assert p.intent.primary == "display"

    def test_with_constraints(self):
        p = define_primitive(
            id="layout-grid",
            version="2.0.0",
            kind=PrimitiveKind.LAYOUT,
            intent=Intent.create(primary="arrange"),
            constraints=Constraint.builder()
                .can_contain("ui/*", "layout-*")
                .max_children(50)
                .build(),
        )
        assert p.constraints is not None
        assert "ui/*" in p.constraints.can_contain
        assert p.constraints.max_children == 50

    def test_with_schema(self):
        p = define_primitive(
            id="test-widget",
            version="1.0.0",
            kind="ui",
            intent=Intent.create(primary="display"),
            schema={
                "config": Schema.object({
                    "title": Schema.string().required().describe("Widget title"),
                    "count": Schema.number().min(0).max(100),
                }).to_json(),
            },
        )
        assert p.schema_def.config is not None
        assert p.schema_def.config["type"] == "object"
        assert "title" in p.schema_def.config["properties"]
        assert "title" in p.schema_def.config["required"]

    def test_with_metadata(self):
        p = define_primitive(
            id="test",
            version="1.0.0",
            kind="ui",
            intent=Intent.create(primary="display"),
            metadata={"display_name": "Test Widget", "tags": ["test"]},
        )
        assert p.metadata is not None
        assert p.metadata.display_name == "Test Widget"
        assert "test" in p.metadata.tags

    def test_validate_definition(self):
        p = define_primitive(
            id="",
            version="",
            kind="ui",
            intent=Intent.create(primary=""),
        )
        errors = p.validate_definition()
        assert len(errors) >= 2
        codes = [e.code for e in errors]
        assert "MISSING_ID" in codes
        assert "MISSING_VERSION" in codes


class TestSchemaBuilder:
    def test_string_schema(self):
        s = Schema.string().max_length(100).describe("A title").to_json()
        assert s["type"] == "string"
        assert s["maxLength"] == 100
        assert s["description"] == "A title"

    def test_number_schema(self):
        s = Schema.number().min(0).max(100).to_json()
        assert s["type"] == "number"
        assert s["minimum"] == 0
        assert s["maximum"] == 100

    def test_integer_schema(self):
        s = Schema.integer().to_json()
        assert s["type"] == "integer"

    def test_boolean_schema(self):
        s = Schema.boolean().default(True).to_json()
        assert s["type"] == "boolean"
        assert s["default"] is True

    def test_enum_schema(self):
        s = Schema.enum(["a", "b", "c"]).to_json()
        assert s["enum"] == ["a", "b", "c"]

    def test_object_schema(self):
        s = Schema.object({
            "name": Schema.string().required(),
            "age": Schema.number(),
        }).to_json()
        assert s["type"] == "object"
        assert "name" in s["properties"]
        assert s["required"] == ["name"]

    def test_array_schema(self):
        s = Schema.array(Schema.string()).min_items(1).to_json()
        assert s["type"] == "array"
        assert s["items"]["type"] == "string"
        assert s["minItems"] == 1

    def test_date_time_schema(self):
        s = Schema.date_time().to_json()
        assert s["format"] == "date-time"


class TestConstraintBuilder:
    def test_full_constraints(self):
        c = (
            Constraint.builder()
            .can_contain("ui/*", "layout-*")
            .allowed_in("root", "layout-*")
            .requires("auth-provider", "ancestor")
            .conflicts_with("legacy-widget")
            .max_instances(3)
            .min_children(1)
            .max_children(10)
            .build()
        )
        assert c.can_contain == ["ui/*", "layout-*"]
        assert c.allowed_in == ["root", "layout-*"]
        assert len(c.requires) == 1
        assert c.requires[0].primitive == "auth-provider"
        assert c.conflicts_with == ["legacy-widget"]
        assert c.max_instances == 3
        assert c.min_children == 1
        assert c.max_children == 10


class TestPortBuilder:
    def test_input_port(self):
        p = Port.input("data", {"type": "object"}).required().describe("Data input").build()
        assert p.name == "data"
        assert p.direction == "input"
        assert p.required is True
        assert p.description == "Data input"

    def test_output_port(self):
        p = Port.output("result", {"type": "string"}).optional().build()
        assert p.name == "result"
        assert p.direction == "output"
        assert p.required is False


class TestValidator:
    def _make_primitives(self):
        return [
            define_primitive(
                id="layout-grid",
                version="1.0.0",
                kind="layout",
                intent=Intent.create(primary="arrange"),
                constraints=Constraint.builder()
                    .can_contain("*")
                    .max_children(50)
                    .build(),
            ),
            define_primitive(
                id="metric-card",
                version="1.0.0",
                kind="ui",
                intent=Intent.create(primary="display"),
                constraints=Constraint.builder()
                    .allowed_in("layout-*")
                    .build(),
            ),
        ]

    def test_valid_composition(self):
        v = create_validator(self._make_primitives())
        tree = CompositionTree(
            root=PrimitiveInstance(
                primitive="layout-grid",
                children=[
                    ChildAssignment(slot="default", primitive="metric-card"),
                ],
            ),
        )
        result = v.validate(tree)
        assert result.valid is True
        assert len(result.errors) == 0
        assert result.composition_id != ""

    def test_unknown_primitive(self):
        v = create_validator(self._make_primitives())
        tree = CompositionTree(
            root=PrimitiveInstance(primitive="nonexistent"),
        )
        result = v.validate(tree)
        assert result.valid is False
        assert result.errors[0].code == "UNKNOWN_PRIMITIVE"

    def test_constraint_violation(self):
        primitives_list = self._make_primitives()
        primitives_list.append(define_primitive(
            id="standalone",
            version="1.0.0",
            kind="ui",
            intent=Intent.create(primary="display"),
            constraints=Constraint.builder().allowed_in("root-only").build(),
        ))

        v = create_validator(primitives_list)
        tree = CompositionTree(
            root=PrimitiveInstance(
                primitive="layout-grid",
                children=[
                    ChildAssignment(slot="default", primitive="standalone"),
                ],
            ),
        )
        result = v.validate(tree)
        assert result.valid is False
        assert any(e.code == "CONSTRAINT_VIOLATION" for e in result.errors)

    def test_max_depth_exceeded(self):
        v = create_validator(self._make_primitives(), max_depth=1)
        tree = CompositionTree(
            root=PrimitiveInstance(
                primitive="layout-grid",
                children=[
                    ChildAssignment(
                        slot="default",
                        primitive="layout-grid",
                        children=[
                            ChildAssignment(slot="default", primitive="metric-card"),
                        ],
                    ),
                ],
            ),
        )
        result = v.validate(tree)
        assert result.valid is False
        assert any(e.code == "MAX_DEPTH_EXCEEDED" for e in result.errors)

    def test_data_pipe_validation(self):
        v = create_validator(self._make_primitives())
        tree = CompositionTree(
            root=PrimitiveInstance(
                primitive="layout-grid",
                instance_id="grid_1",
                children=[
                    ChildAssignment(
                        slot="default",
                        primitive="metric-card",
                        instance_id="card_1",
                    ),
                ],
            ),
            data_pipes=[
                DataPipe.model_validate({
                    "from": {"instance_id": "nonexistent", "port": "out"},
                    "to": {"instance_id": "card_1", "port": "in"},
                }),
            ],
        )
        result = v.validate(tree)
        assert result.valid is False
        assert any(e.code == "INVALID_PIPE" for e in result.errors)
