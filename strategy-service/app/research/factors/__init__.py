"""Factor engine package — exports REGISTRY and all factor classes."""

from .base import (
    REGISTRY,
    FactorKind,
    FactorSpec,
    CrossSectionalFactor,
    TimeSeriesFactor,
    compute_factor,
    register,
)

# Import factor modules to trigger registration
from . import price_volume  # noqa: F401
from . import technical  # noqa: F401
from . import cross_sectional  # noqa: F401
from . import microstructure  # noqa: F401
from . import cross_asset  # noqa: F401

__all__ = [
    "REGISTRY",
    "FactorKind",
    "FactorSpec",
    "CrossSectionalFactor",
    "TimeSeriesFactor",
    "compute_factor",
    "register",
]
