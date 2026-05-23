"""
Factor engine base classes, registry, and post-processing.

Exports:
    FactorKind, FactorSpec, TimeSeriesFactor, CrossSectionalFactor,
    REGISTRY, register, compute_factor
"""

from dataclasses import dataclass, field
from enum import Enum
from typing import Protocol, Union

import numpy as np
import pandas as pd


class FactorKind(str, Enum):
    TIME_SERIES = "time_series"
    CROSS_SECTION = "cross_sectional"


@dataclass(frozen=True)
class FactorSpec:
    """Immutable metadata for a single factor."""

    factor_id: str
    kind: FactorKind
    category: str
    formula: str
    horizon: str
    params: dict = field(default_factory=dict)
    neutralization: tuple = ()
    winsorize: tuple = (0.01, 0.99)
    standardize: str = "zscore"
    rationale: str = ""
    requires_kind: str = "SINGLE"


class TimeSeriesFactor(Protocol):
    spec: FactorSpec

    def compute(self, df: pd.DataFrame) -> pd.Series: ...


class CrossSectionalFactor(Protocol):
    spec: FactorSpec

    def compute(self, panel: pd.DataFrame) -> pd.DataFrame: ...


REGISTRY: dict[str, Union[TimeSeriesFactor, CrossSectionalFactor]] = {}


def register(factor):
    """Decorator / function to register a factor instance."""
    REGISTRY[factor.spec.factor_id] = factor
    return factor


def _winsorize(series: pd.Series, lo: float, hi: float) -> pd.Series:
    """Winsorize at quantiles *lo* and *hi*."""
    q_lo = series.quantile(lo)
    q_hi = series.quantile(hi)
    return series.clip(q_lo, q_hi)


def _standardize(series: pd.Series, method: str) -> pd.Series:
    """Standardize or rank a factor series."""
    if method == "zscore":
        std = series.std()
        if std == 0:
            return pd.Series(0.0, index=series.index)
        return (series - series.mean()) / std
    if method == "rank":
        return series.rank(pct=True)
    return series


def compute_factor(factor_id: str, df: pd.DataFrame) -> pd.Series:
    """Look up a registered factor, compute raw values, and post-process."""
    f = REGISTRY[factor_id]
    raw = f.compute(df)
    return _post_process(raw, f.spec)


def _post_process(raw: pd.Series, spec: FactorSpec) -> pd.Series:
    """Winsorize + standardize a raw factor series."""
    result = raw.copy()
    lo, hi = (
        spec.winsorize
        if len(spec.winsorize) == 2
        else (0.01, 0.99)
    )
    result = _winsorize(result, lo, hi)
    if spec.standardize != "none":
        result = _standardize(result, spec.standardize)
    return result
