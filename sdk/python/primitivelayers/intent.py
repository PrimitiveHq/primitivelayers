"""Intent builder for defining primitive purpose."""

from __future__ import annotations

from primitivelayers.types import Intent as IntentModel


class Intent:
    """Factory for creating intent definitions."""

    @staticmethod
    def create(
        primary: str,
        description: str = "",
        categories: list[str] | None = None,
        capabilities: list[str] | None = None,
        examples: list[str] | None = None,
    ) -> IntentModel:
        return IntentModel(
            primary=primary,
            description=description,
            categories=categories or [],
            capabilities=capabilities or [],
            examples=examples or [],
        )
