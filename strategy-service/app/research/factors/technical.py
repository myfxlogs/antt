"""
Additional technical factors (extensible catalog).

Currently provides placeholder stubs for:
  - MA deviation
  - Channel position
"""

import pandas as pd

from .base import FactorKind, FactorSpec, register, TimeSeriesFactor


class MADeviationFactor:
    """Placeholder: MA deviation factor (close relative to MA)."""

    spec = FactorSpec(
        factor_id="ma_dev_20",
        kind=FactorKind.TIME_SERIES,
        category="technical",
        formula="(close - MA(20)) / close",
        horizon="20D",
        rationale="Deviation from moving average captures mean-reversion tendency",
    )

    def compute(self, df: pd.DataFrame) -> pd.Series:
        close = df["close"]
        ma = close.rolling(20).mean()
        return (close - ma) / close


class ChannelPositionFactor:
    """Placeholder: Donchian channel position (close vs high/low range)."""

    spec = FactorSpec(
        factor_id="channel_pos_20",
        kind=FactorKind.TIME_SERIES,
        category="technical",
        formula="(close - LLV(20)) / (HHV(20) - LLV(20))",
        horizon="20D",
        rationale="Price position within Donchian channel indicates breakout/range conditions",
    )

    def compute(self, df: pd.DataFrame) -> pd.Series:
        high, low, close = df["high"], df["low"], df["close"]
        hhv = high.rolling(20).max()
        llv = low.rolling(20).min()
        denom = hhv - llv
        denom = denom.replace(0, float("nan"))
        return (close - llv) / denom


register(MADeviationFactor())
register(ChannelPositionFactor())
