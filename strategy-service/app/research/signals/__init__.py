"""Signal engine package."""

from .registry import REGISTRY, SignalSpec, generate_signal, register_signal
from . import rules  # noqa: F401 — triggers signal registration

__all__ = ["REGISTRY", "SignalSpec", "generate_signal", "register_signal"]
