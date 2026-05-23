"""
Quantitative research platform — factors, signals, evaluation, and tasks.
"""

from .factors.base import FactorKind, FactorSpec, REGISTRY, compute_factor, register

__all__ = [
    "FactorKind",
    "FactorSpec",
    "REGISTRY",
    "compute_factor",
    "register",
]
