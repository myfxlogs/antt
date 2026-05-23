"""
Built-in time-series factors (5 TS factors).

mom_20, rev_5, vol_20, atr_pct_14, rsi_dev_14
"""

import numpy as np
import pandas as pd

from .base import FactorKind, FactorSpec, register, TimeSeriesFactor


class Mom20Factor:
    spec = FactorSpec(
        factor_id="mom_20",
        kind=FactorKind.TIME_SERIES,
        category="momentum",
        formula="close / close.shift(20) - 1",
        horizon="20D",
        rationale="Price momentum reflects trend-following behavior",
        requires_kind="SINGLE",
    )

    def compute(self, df: pd.DataFrame) -> pd.Series:
        close = df["close"]
        return close / close.shift(20) - 1.0


class Rev5Factor:
    spec = FactorSpec(
        factor_id="rev_5",
        kind=FactorKind.TIME_SERIES,
        category="momentum",
        formula="-(close / close.shift(5) - 1)",
        horizon="5D",
        rationale="Short-term reversal captures mean-reversion",
        requires_kind="SINGLE",
    )

    def compute(self, df: pd.DataFrame) -> pd.Series:
        close = df["close"]
        return -(close / close.shift(5) - 1.0)


class Vol20Factor:
    spec = FactorSpec(
        factor_id="vol_20",
        kind=FactorKind.TIME_SERIES,
        category="volatility",
        formula="log_return.rolling(20).std()",
        horizon="20D",
        rationale="Realized volatility as a risk proxy",
        requires_kind="SINGLE",
    )

    def compute(self, df: pd.DataFrame) -> pd.Series:
        close = df["close"]
        r = np.log(close / close.shift(1))
        return r.rolling(20).std()


class ATRPct14Factor:
    spec = FactorSpec(
        factor_id="atr_pct_14",
        kind=FactorKind.TIME_SERIES,
        category="volatility",
        formula="ATR(14) / close",
        horizon="14D",
        rationale="Normalized ATR for cross-instrument comparability",
        requires_kind="SINGLE",
    )

    def compute(self, df: pd.DataFrame) -> pd.Series:
        high, low, close = df["high"], df["low"], df["close"]
        prev_close = close.shift(1)
        tr = pd.concat(
            [
                high - low,
                (high - prev_close).abs(),
                (low - prev_close).abs(),
            ],
            axis=1,
        ).max(axis=1)
        atr = tr.rolling(14).mean()
        return atr / close


class RSIDev14Factor:
    spec = FactorSpec(
        factor_id="rsi_dev_14",
        kind=FactorKind.TIME_SERIES,
        category="technical",
        formula="RSI(14) - 50",
        horizon="14D",
        rationale="RSI deviation signals overbought/oversold conditions",
        requires_kind="SINGLE",
    )

    def compute(self, df: pd.DataFrame) -> pd.Series:
        close = df["close"]
        delta = close.diff()
        gain = delta.clip(lower=0)
        loss = (-delta).clip(lower=0)
        avg_gain = gain.rolling(14).mean()
        avg_loss = loss.rolling(14).mean()
        rs = avg_gain / avg_loss.replace(0, np.nan)
        rsi = 100.0 - (100.0 / (1.0 + rs))
        return rsi - 50.0


# Register all TS factors
register(Mom20Factor())
register(Rev5Factor())
register(Vol20Factor())
register(ATRPct14Factor())
register(RSIDev14Factor())
