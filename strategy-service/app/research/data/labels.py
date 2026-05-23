"""Label construction: fixed-horizon and triple-barrier methods."""

import numpy as np
import pandas as pd


def fixed_horizon_label(close: pd.Series, horizon: int) -> pd.Series:
    """Future N-bar return label.

    Args:
        close: Price series.
        horizon: Number of bars forward.

    Returns:
        Series of future returns: close[t+horizon] / close[t] - 1.
        Last *horizon* values are NaN.
    """
    return close.shift(-horizon) / close - 1.0


def triple_barrier_label(
    high: pd.Series,
    low: pd.Series,
    close: pd.Series,
    pt_atr_mult: float,
    sl_atr_mult: float,
    t1: int,
    atr_period: int = 14,
) -> tuple:
    """Triple-barrier labeling: upper, lower, or time barrier.

    For each entry at bar t, the label is determined by which barrier
    is hit first within the horizon [t+1, t+t1]:
      - Upper (profit-taking): +1
      - Lower (stop-loss):      -1
      - Time expiry:             0

    Args:
        high: High price series.
        low: Low price series.
        close: Close price series.
        pt_atr_mult: Profit-taking multiplier on ATR.
        sl_atr_mult: Stop-loss multiplier on ATR.
        t1: Maximum holding period (bars).
        atr_period: ATR lookback period.

    Returns:
        Tuple of (label: pd.Series of {+1, -1, 0, NaN},
                  t_event: pd.Series of actual exit bar index).
    """
    n = len(close)
    true_range = pd.concat(
        [
            high - low,
            (high - close.shift(1)).abs(),
            (low - close.shift(1)).abs(),
        ],
        axis=1,
    ).max(axis=1)
    atr = true_range.rolling(atr_period).mean()
    label = pd.Series(np.nan, index=close.index)
    t_event = pd.Series(np.nan, index=close.index, dtype=float)

    for t in range(n - 1):
        entry_price = close.iloc[t]
        if np.isnan(entry_price) or np.isnan(atr.iloc[t]):
            continue
        upper = entry_price + pt_atr_mult * atr.iloc[t]
        lower = entry_price - sl_atr_mult * atr.iloc[t]
        end = min(t + t1 + 1, n)

        hit = False
        for tau in range(t + 1, end):
            if high.iloc[tau] >= upper:
                label.iloc[t] = 1.0
                t_event.iloc[t] = float(tau)
                hit = True
                break
            if low.iloc[tau] <= lower:
                label.iloc[t] = -1.0
                t_event.iloc[t] = float(tau)
                hit = True
                break
        if not hit:
            label.iloc[t] = 0.0
            t_event.iloc[t] = float(end - 1)

    return label, t_event
