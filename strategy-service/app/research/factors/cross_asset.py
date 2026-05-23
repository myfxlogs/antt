"""Cross-asset correlation factors: dxy_correlation, spx_correlation."""

import numpy as np
import pandas as pd

from .base import FactorKind, FactorSpec, register, TimeSeriesFactor


def dxy_correlation(
    close: pd.Series, dxy: pd.Series, window: int = 20
) -> pd.Series:
    """Rolling Pearson correlation between asset close returns and DXY returns.

    Args:
        close: Asset close price series.
        dxy: DXY index close price series (must have overlapping index).
        window: Rolling window length.

    Returns:
        Series of rolling correlations. NaN where insufficient overlap.
    """
    if close.empty or dxy.empty:
        return pd.Series(np.nan, index=close.index)
    common = close.dropna().index.intersection(dxy.dropna().index)
    if len(common) < window:
        return pd.Series(np.nan, index=close.index)
    asset_ret = close.loc[common].pct_change()
    dxy_ret = dxy.loc[common].pct_change()
    corr = asset_ret.rolling(window).corr(dxy_ret)
    return corr.reindex(close.index)


def spx_correlation(
    close: pd.Series, spx: pd.Series, window: int = 20
) -> pd.Series:
    """Rolling Pearson correlation between asset close returns and SPX returns.

    Args:
        close: Asset close price series.
        spx: SPX index close price series (must have overlapping index).
        window: Rolling window length.

    Returns:
        Series of rolling correlations. NaN where insufficient overlap.
    """
    if close.empty or spx.empty:
        return pd.Series(np.nan, index=close.index)
    common = close.dropna().index.intersection(spx.dropna().index)
    if len(common) < window:
        return pd.Series(np.nan, index=close.index)
    asset_ret = close.loc[common].pct_change()
    spx_ret = spx.loc[common].pct_change()
    corr = asset_ret.rolling(window).corr(spx_ret)
    return corr.reindex(close.index)


class DXYCorrelationFactor:
    """Factor: asset-DXY rolling correlation.  External DXY series set via
    ``set_external`` before compute."""

    spec = FactorSpec(
        factor_id="dxy_corr_20",
        kind=FactorKind.TIME_SERIES,
        category="cross_asset",
        formula="rolling_corr(returns, dxy_returns, 20)",
        horizon="20D",
        params={"window": 20},
        rationale="DXY correlation captures USD-driven risk-on/risk-off dynamics",
        requires_kind="SINGLE",
    )

    def __init__(self) -> None:
        self._dxy: pd.Series | None = None

    def set_external(self, dxy: pd.Series) -> None:
        """Supply the DXY benchmark series before calling compute."""
        self._dxy = dxy

    def compute(self, df: pd.DataFrame) -> pd.Series:
        if self._dxy is None:
            return pd.Series(np.nan, index=df.index)
        return dxy_correlation(df["close"], self._dxy,
                               self.spec.params.get("window", 20))


class SPXCorrelationFactor:
    """Factor: asset-SPX rolling correlation.  External SPX series set via
    ``set_external`` before compute."""

    spec = FactorSpec(
        factor_id="spx_corr_20",
        kind=FactorKind.TIME_SERIES,
        category="cross_asset",
        formula="rolling_corr(returns, spx_returns, 20)",
        horizon="20D",
        params={"window": 20},
        rationale="SPX correlation captures equity-beta exposure",
        requires_kind="SINGLE",
    )

    def __init__(self) -> None:
        self._spx: pd.Series | None = None

    def set_external(self, spx: pd.Series) -> None:
        """Supply the SPX benchmark series before calling compute."""
        self._spx = spx

    def compute(self, df: pd.DataFrame) -> pd.Series:
        if self._spx is None:
            return pd.Series(np.nan, index=df.index)
        return spx_correlation(df["close"], self._spx,
                               self.spec.params.get("window", 20))


# Register cross-asset factors
register(DXYCorrelationFactor())
register(SPXCorrelationFactor())
