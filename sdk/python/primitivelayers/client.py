"""HTTP client for the PrimitiveLayers discovery protocol."""

from __future__ import annotations

from typing import Any, Optional

import httpx

from primitivelayers.types import (
    Primitive,
    CompositionTree,
    ValidationResult,
)


class PLClient:
    """HTTP client for interacting with a PrimitiveLayers server.

    Args:
        base_url: Base URL of the PL server (e.g., "http://localhost:8080/.well-known/primitivelayers").
        timeout: Request timeout in seconds.
    """

    def __init__(self, base_url: str, timeout: float = 30.0) -> None:
        self._base_url = base_url.rstrip("/")
        self._client = httpx.Client(
            base_url=self._base_url,
            timeout=timeout,
            headers={"Content-Type": "application/json"},
        )

    def close(self) -> None:
        """Close the HTTP client."""
        self._client.close()

    def __enter__(self) -> PLClient:
        return self

    def __exit__(self, *args: Any) -> None:
        self.close()

    def discover(self) -> dict[str, Any]:
        """Get the discovery manifest from the server."""
        resp = self._client.get("/discover")
        resp.raise_for_status()
        return resp.json()

    def list_primitives(
        self,
        kind: Optional[str] = None,
        intent: Optional[str] = None,
        page: int = 1,
        per_page: int = 20,
    ) -> dict[str, Any]:
        """List registered primitives with optional filtering."""
        params: dict[str, Any] = {"page": page, "per_page": per_page}
        if kind:
            params["kind"] = kind
        if intent:
            params["intent"] = intent
        resp = self._client.get("/primitives", params=params)
        resp.raise_for_status()
        return resp.json()

    def get_primitive(self, primitive_id: str) -> dict[str, Any]:
        """Get a single primitive definition by ID."""
        resp = self._client.get(f"/primitives/{primitive_id}")
        resp.raise_for_status()
        return resp.json()

    def get_schema(self, primitive_id: str) -> dict[str, Any]:
        """Get the configuration schema for a primitive."""
        resp = self._client.get(f"/primitives/{primitive_id}/schema")
        resp.raise_for_status()
        return resp.json()

    def get_constraints(self, primitive_id: Optional[str] = None) -> dict[str, Any]:
        """Get constraints for a primitive or all primitives."""
        if primitive_id:
            resp = self._client.get(f"/constraints/{primitive_id}")
        else:
            resp = self._client.get("/constraints")
        resp.raise_for_status()
        return resp.json()

    def validate_composition(self, composition: CompositionTree) -> ValidationResult:
        """Validate a composition tree against the server."""
        payload = {"composition": composition.model_dump(by_alias=True)}
        resp = self._client.post("/compose/validate", json=payload)
        resp.raise_for_status()
        return ValidationResult(**resp.json())

    def render_composition(
        self,
        composition: CompositionTree,
        target: str = "json-tree",
        options: Optional[dict[str, Any]] = None,
    ) -> dict[str, Any]:
        """Render a composition using the server's render engine."""
        payload: dict[str, Any] = {
            "composition": composition.model_dump(by_alias=True),
            "target": target,
        }
        if options:
            payload["options"] = options
        resp = self._client.post("/compose/render", json=payload)
        resp.raise_for_status()
        return resp.json()

    def health(self) -> dict[str, Any]:
        """Check server health."""
        resp = self._client.get("/health")
        resp.raise_for_status()
        return resp.json()
