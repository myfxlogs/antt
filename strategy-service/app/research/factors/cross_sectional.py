"""
Built-in cross-sectional factors (2 XS factors).

xs_mom_20, xs_vol_20 — operate on panel DataFrames (index=time, columns=symbol).
"""

import numpy as np
import pandas as pd

from .base import FactorKind, FactorSpec, register, CrossSectionalFactor


class XSMom20Factor:
    spec = FactorSpec(
        factor_id="xs_mom_20",
        kind=FactorKind.CROSS_SECTION,
        category="cross_sectional",
        formula="cs_zscore(mom_20) * -1",
        horizon="20D",
        rationale="Cross-sectional winner-reversal in a fixed universe",
        requires_kind="PANEL",
    )

    def compute(self, panel: pd.DataFrame) -> pd.DataFrame:
        """For each time t, compute mom_20 across symbols, then CS zscore, negate.

        Args:
            panel: MultiIndex DataFrame (time, symbol) with a 'close' column.
                   Or a 2-D DataFrame with time index and symbol columns.

        Returns:
            DataFrame with same shape as input, containing CS factor values.
        """
        if isinstance(panel.columns, pd.MultiIndex):
            close = panel["close"]
        else:
            close = panel

        # Compute TS mom_20 for each symbol
        mom = close / close.shift(20) - 1.0

        # Cross-sectional zscore per row
        row_mean = mom.mean(axis=1)
        row_std = mom.std(axis=1)
        row_std = row_std.replace(0, np.nan)
        xs_z = (mom.subtract(row_mean, axis=0)).div(row_std, axis=0)

        # Negate for winner-reversal
        return -xs_z


class XSVol20Factor:
    spec = FactorSpec(
        factor_id="xs_vol_20",
        kind=FactorKind.CROSS_SECTION,
        category="cross_sectional",
        formula="cs_rank(vol_20)",
        horizon="20D",
        rationale="Low-volatility anomaly in cross-section",
        requires_kind="PANEL",
    )

    def compute(self, panel: pd.DataFrame) -> pd.DataFrame:
        """For each time t, compute vol_20 across symbols, then CS rank.

        Args:
            panel: MultiIndex or symbol-columned DataFrame with a 'close' column.

        Returns:
            DataFrame with CS rank values.
        """
        if isinstance(panel.columns, pd.MultiIndex):
            close = panel["close"]
        else:
            close = panel

        # TS log-return volatility
        r = np.log(close / close.shift(1))
        vol = r.rolling(20).std()

        # Cross-sectional rank per row
        return vol.rank(axis=1, pct=True)


register(XSMom20Factor())
register(XSVol20Factor())
