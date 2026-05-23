"""
Microstructure factors from tick/spread data.

spread_factor, order_imbalance — both registered as TimeSeriesFactors.
"""

import numpy as np
import pandas as pd

from .base import FactorKind, FactorSpec, register, TimeSeriesFactor


class SpreadFactor:
    """Bid-ask spread as a fraction of mid-price, rolling mean."""

    spec = FactorSpec(
        factor_id="spread",
        kind=FactorKind.TIME_SERIES,
        category="microstructure",
        formula="(ask - bid) / mid rolling mean",
        horizon="5D",
        params={"window": 5},
        rationale="Effective spread captures liquidity cost and information asymmetry",
        requires_kind="SINGLE",
    )

    def compute(self, df: pd.DataFrame) -> pd.Series:
        required = {"bid", "ask"}
        if not required.issubset(df.columns):
            return pd.Series(np.nan, index=df.index, name="spread")
        bid = df["bid"]
        ask = df["ask"]
        mid = (bid + ask) / 2.0
        mid = mid.replace(0, np.nan)
        spread = (ask - bid) / mid
        window = self.spec.params.get("window", 5)
        return spread.rolling(window, min_periods=1).mean().rename("spread")


class OrderImbalanceFactor:
    """Buy volume proportion minus 0.5 — signed order flow imbalance."""

    spec = FactorSpec(
        factor_id="order_imbalance",
        kind=FactorKind.TIME_SERIES,
        category="microstructure",
        formula="buy_volume / total_volume - 0.5",
        horizon="5D",
        params={"window": 20},
        rationale="Order imbalance signals directional pressure in order flow",
        requires_kind="SINGLE",
    )

    def compute(self, df: pd.DataFrame) -> pd.Series:
        required = {"buy_volume", "total_volume"}
        missing = required - set(df.columns)
        if missing:
            if "tick_volume" in df.columns and "volume" in df.columns:
                buy_vol = df["tick_volume"].fillna(0)
                total_vol = df["volume"].replace(0, np.nan)
                ratio = buy_vol / total_vol
                window = self.spec.params.get("window", 20)
                imbalance = ratio.rolling(window, min_periods=1).mean()
                return (imbalance - 0.5).rename("order_imbalance")
            return pd.Series(np.nan, index=df.index, name="order_imbalance")
        buy = df["buy_volume"].fillna(0)
        total = df["total_volume"].replace(0, np.nan)
        window = self.spec.params.get("window", 20)
        ratio = (buy / total).rolling(window, min_periods=1).mean()
        return (ratio - 0.5).rename("order_imbalance")


# Register microstructure factors
register(SpreadFactor())
register(OrderImbalanceFactor())
