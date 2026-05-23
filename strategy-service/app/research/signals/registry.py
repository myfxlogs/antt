"""Signal engine — registry, rule engine, and evaluation."""

from dataclasses import dataclass, field

import numpy as np
import pandas as pd

from ..factors.base import FactorKind, FactorSpec


@dataclass(frozen=True)
class SignalSpec:
    """Immutable specification for a trading signal."""
    signal_id: str
    base_factor_id: str
    rule: str  # threshold_zscore | breakout | crossover
    params_default: dict = field(default_factory=dict)
    regime: str = "any"  # trend | range | any
    horizon: str = "5D"


REGISTRY: dict[str, SignalSpec] = {}


def register_signal(spec: SignalSpec) -> SignalSpec:
    """Register a signal specification."""
    REGISTRY[spec.signal_id] = spec
    return spec


def generate_signal(factor_values: pd.Series, spec: SignalSpec) -> pd.Series:
    """Apply a signal rule to a factor series.

    Args:
        factor_values: Factor time series.
        spec: Signal specification with rule and default params.

    Returns:
        Series of {+1, -1, 0} signals.
    """
    fv = factor_values.dropna()
    if len(fv) < 2:
        return pd.Series(0, index=factor_values.index)

    if spec.rule == "threshold_zscore":
        threshold = spec.params_default.get("threshold", 1.0)
        signal = pd.Series(0, index=fv.index)
        signal[fv >= threshold] = 1
        signal[fv <= -threshold] = -1
        return signal.reindex(factor_values.index, fill_value=0)

    elif spec.rule == "breakout":
        upper = spec.params_default.get("upper", 1.5)
        lower = spec.params_default.get("lower", -1.5)
        signal = pd.Series(0, index=fv.index)
        signal[fv > upper] = 1
        signal[fv < lower] = -1
        return signal.reindex(factor_values.index, fill_value=0)

    elif spec.rule == "crossover":
        threshold = spec.params_default.get("threshold", 0.5)
        diff = fv - fv.shift(1)
        signal = pd.Series(0, index=fv.index)
        signal[(diff > 0) & (fv.abs() >= threshold)] = 1
        signal[(diff < 0) & (fv.abs() >= threshold)] = -1
        return signal.reindex(factor_values.index, fill_value=0)

    else:
        return pd.Series(0, index=factor_values.index)
