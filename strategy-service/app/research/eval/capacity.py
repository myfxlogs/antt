"""Capacity analysis — Sharpe decay across AUM levels."""

import numpy as np
import pandas as pd


def capacity_curve(
    returns: pd.Series,
    aum_levels: list = None,
    slippage_model: str = "sqrt",
    periods_per_year: int = 252,
) -> dict:
    """Compute Sharpe decay across AUM levels.

    Args:
        returns: Period return series (pre-cost).
        aum_levels: List of AUM amounts [1e3, 1e4, 1e5, 1e6].
        slippage_model: 'sqrt' or 'linear'.
        periods_per_year: Annualization factor.

    Returns:
        Dict with keys: aum_levels, sharpes, capacity_estimate.
    """
    if aum_levels is None:
        aum_levels = [1e3, 1e4, 1e5, 1e6]

    returns = returns.dropna()
    daily_vol = returns.std()
    base_sharpe = returns.mean() / daily_vol * np.sqrt(periods_per_year) if daily_vol > 0 else 0.0

    sharpes = []
    for aum in aum_levels:
        # Slippage proportional to sqrt(order / daily_volume) or linear
        if slippage_model == "sqrt":
            slippage = daily_vol * np.sqrt(aum / 1e6) * 0.01
        else:
            slippage = aum / 1e7 * daily_vol

        net_returns = returns - slippage
        net_std = net_returns.std()
        if net_std > 0:
            net_sharpe = net_returns.mean() / net_std * np.sqrt(periods_per_year)
        else:
            net_sharpe = 0.0
        sharpes.append(round(float(net_sharpe), 4))

    # Capacity estimate: AUM where Sharpe drops to 50% of base
    capacity = aum_levels[-1]
    for i, sr in enumerate(sharpes):
        if base_sharpe > 0 and sr < base_sharpe * 0.5:
            capacity = aum_levels[i]
            break

    return {
        "aum_levels": aum_levels,
        "sharpes": sharpes,
        "base_sharpe": round(float(base_sharpe), 4),
        "capacity_estimate": capacity,
    }
