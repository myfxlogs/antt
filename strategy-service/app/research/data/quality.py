"""Data quality assessment for research datasets."""

import numpy as np
import pandas as pd


def assess_quality(df: pd.DataFrame, expected_freq: str = "1h") -> dict:
    """Compute quality metrics for an OHLCV DataFrame.

    Args:
        df: DataFrame indexed by timestamp with OHLCV columns.
        expected_freq: Expected temporal frequency.

    Returns:
        Dict with keys: missing_pct, gap_count, spike_count, freeze_count,
        unique_dates.
    """
    if df.empty:
        return {
            "missing_pct": 1.0,
            "gap_count": 0,
            "spike_count": 0,
            "freeze_count": 0,
            "unique_dates": 0,
        }
    total = len(df)
    # Missing percentage
    missing_pct = df.isnull().any(axis=1).mean()

    # Gap count
    expected = pd.date_range(df.index.min(), df.index.max(), freq=expected_freq)
    gap_count = len(expected.difference(df.index))

    # Spike count (close returns > 5 std)
    close = df.get("close", pd.Series(dtype=float))
    if len(close) > 1:
        returns = np.log(close / close.shift(1)).dropna()
        std = returns.std()
        spike_count = int((returns.abs() > 5 * std).sum()) if std > 0 else 0
    else:
        spike_count = 0

    # Freeze count (consecutive identical closes)
    if len(close) > 1:
        freeze_count = int((close.diff() == 0).sum())
    else:
        freeze_count = 0

    # Unique dates
    unique_dates = len(set(df.index.date))

    return {
        "missing_pct": round(float(missing_pct), 4),
        "gap_count": gap_count,
        "spike_count": spike_count,
        "freeze_count": freeze_count,
        "unique_dates": unique_dates,
    }


def is_sufficient(
    df: pd.DataFrame, min_bars: int, max_missing_pct: float = 0.05
) -> bool:
    """Check if the dataset meets minimum quality thresholds.

    Args:
        df: DataFrame to assess.
        min_bars: Minimum number of valid bars required.
        max_missing_pct: Maximum allowable missing-data fraction.

    Returns:
        True if the dataset is sufficient for research.
    """
    if df.empty:
        return False
    if len(df) < min_bars:
        return False
    missing = df.isnull().any(axis=1).mean()
    return missing <= max_missing_pct
