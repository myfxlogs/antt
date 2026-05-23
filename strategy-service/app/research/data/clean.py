"""Data cleaning utilities for OHLCV data."""

import numpy as np
import pandas as pd


def clean_ohlcv(df: pd.DataFrame) -> pd.DataFrame:
    """Clean raw OHLCV data: deduplicate, sort, fill gaps, remove zero/NaN rows.

    Args:
        df: DataFrame indexed by timestamp with columns [open, high, low, close, volume].

    Returns:
        Cleaned DataFrame.
    """
    if df.empty:
        return df

    df = df.copy()
    # Remove duplicate timestamps (keep first)
    df = df[~df.index.duplicated(keep="first")]
    # Sort by time
    df = df.sort_index()
    # Drop rows where any OHLC is zero or NaN
    ohlc_cols = [c for c in ["open", "high", "low", "close"] if c in df.columns]
    mask = (df[ohlc_cols] > 0).all(axis=1) & df[ohlc_cols].notna().all(axis=1)
    df = df[mask]
    # Forward-fill gaps (max 3 consecutive bars)
    df = df.asfreq(pd.infer_freq(df.index) or "1h")
    for col in ohlc_cols:
        df[col] = df[col].ffill(limit=3)
    if "volume" in df.columns:
        df["volume"] = df["volume"].ffill(limit=3).fillna(0)
    df = df.dropna(subset=ohlc_cols)
    return df


def detect_gaps(df: pd.DataFrame, expected_freq: str = "1h") -> dict:
    """Detect missing bars (temporal gaps) in the DataFrame.

    Args:
        df: DataFrame with DatetimeIndex.
        expected_freq: Expected frequency as pandas offset string.

    Returns:
        Dict with 'gap_count' (int) and 'gap_locations' (list of tuples).
    """
    if df.empty:
        return {"gap_count": 0, "gap_locations": []}
    expected = pd.date_range(df.index.min(), df.index.max(), freq=expected_freq)
    missing = expected.difference(df.index)
    return {"gap_count": len(missing), "gap_locations": list(missing[:20])}


def detect_spikes(df: pd.DataFrame, threshold: float = 5.0) -> dict:
    """Detect price spikes based on log-return deviations.

    Args:
        df: DataFrame containing 'close' column.
        threshold: Number of standard deviations above which a return is flagged.

    Returns:
        Dict with 'spike_count' (int) and 'spike_indices' (list).
    """
    if df.empty or "close" not in df.columns:
        return {"spike_count": 0, "spike_indices": []}
    returns = np.log(df["close"] / df["close"].shift(1)).dropna()
    std = returns.std()
    if std == 0:
        return {"spike_count": 0, "spike_indices": []}
    spikes = returns[returns.abs() > threshold * std]
    return {"spike_count": len(spikes), "spike_indices": list(spikes.index[:20])}
