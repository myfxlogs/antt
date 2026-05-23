"""
Model/feature drift monitoring.

Population Stability Index (PSI), Kolmogorov-Smirnov test,
rolling IC monitor, and drift detection.
"""

import numpy as np
import pandas as pd
from scipy import stats


def psi(
    expected: pd.Series,
    actual: pd.Series,
    bins: int = 10,
) -> float:
    """Population Stability Index between expected and actual distributions.

    Args:
        expected: Reference distribution (e.g., training data).
        actual: Current distribution (e.g., production data).
        bins: Number of bins for discretization.

    Returns:
        PSI value. < 0.1 = stable, 0.1-0.25 = moderate, > 0.25 = significant.
    """
    expected = expected.dropna()
    actual = actual.dropna()
    if len(expected) < 2 or len(actual) < 2:
        return 0.0

    combined = pd.concat([expected, actual])
    bin_edges = np.percentile(combined, np.linspace(0, 100, bins + 1))
    bin_edges = np.unique(bin_edges)

    if len(bin_edges) < 2:
        return 0.0

    e_counts, _ = np.histogram(expected, bins=bin_edges)
    a_counts, _ = np.histogram(actual, bins=bin_edges)

    # Add small epsilon to avoid division by zero
    e_pct = (e_counts + 0.5) / (e_counts.sum() + 0.5)
    a_pct = (a_counts + 0.5) / (a_counts.sum() + 0.5)

    # PSI formula
    psi_values = (a_pct - e_pct) * np.log(a_pct / e_pct)
    psi_values = psi_values[~np.isnan(psi_values)]
    return float(psi_values.sum())


def ks_test(expected: pd.Series, actual: pd.Series) -> float:
    """Kolmogorov-Smirnov test statistic between two distributions.

    Args:
        expected: Reference data.
        actual: Current data.

    Returns:
        KS statistic in [0, 1]. Higher = more drift.
    """
    expected = expected.dropna()
    actual = actual.dropna()
    if len(expected) < 2 or len(actual) < 2:
        return 0.0
    result = stats.ks_2samp(expected, actual)
    return float(result.statistic)


def rolling_ic_monitor(
    factor_values: pd.Series,
    forward_returns: pd.Series,
    window: int = 60,
) -> pd.Series:
    """Compute rolling Spearman rank IC for a factor.

    Args:
        factor_values: Factor time series.
        forward_returns: Forward return time series.
        window: Rolling window size.

    Returns:
        Series of rolling IC values.
    """
    common = factor_values.index.intersection(forward_returns.index)
    fv = factor_values.loc[common]
    ret = forward_returns.loc[common]
    n = len(fv)
    if n < window:
        return pd.Series(dtype=float)

    rolling_ic = pd.Series(np.nan, index=fv.index)
    for i in range(window, n):
        f_win = fv.iloc[i - window : i]
        r_win = ret.iloc[i - window : i]
        rolling_ic.iloc[i] = f_win.rank().corr(r_win.rank())
    return rolling_ic


def detect_drift(
    reference_stats: dict,
    current_stats: dict,
    threshold: float = 0.1,
) -> dict:
    """Compare reference statistics against current, flag breaches.

    Args:
        reference_stats: Dict of metric_name -> value from training.
        current_stats: Dict of metric_name -> value from production.
        threshold: Relative change threshold to trigger alert.

    Returns:
        Dict with keys: drift_detected (bool), breaches (list of dicts).
    """
    breaches = []
    for key in reference_stats:
        ref_val = reference_stats[key]
        cur_val = current_stats.get(key)
        if cur_val is None or ref_val == 0:
            continue
        change = abs(cur_val - ref_val) / (abs(ref_val) + 1e-8)
        if change > threshold:
            breaches.append({
                "metric": key,
                "reference": ref_val,
                "current": cur_val,
                "change_pct": round(change * 100, 2),
            })

    return {
        "drift_detected": len(breaches) > 0,
        "breaches": breaches,
    }
