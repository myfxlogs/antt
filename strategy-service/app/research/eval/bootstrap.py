"""
Stationary block bootstrap for confidence intervals.

References:
    Politis & Romano (1994), "The Stationary Bootstrap"
"""

import numpy as np
import pandas as pd


def _optimal_block_length(n: int) -> int:
    """Heuristic for block length selection."""
    return max(5, int(np.sqrt(n)))


def stationary_block_bootstrap(
    returns: pd.Series,
    n_iter: int = 1000,
    block_len: int = None,
) -> list:
    """Generate bootstrap samples using stationary block bootstrap.

    Args:
        returns: Period return series.
        n_iter: Number of bootstrap iterations.
        block_len: Block length (auto-selected if None).

    Returns:
        List of bootstrapped return Series.
    """
    returns = returns.dropna()
    n = len(returns)
    if n < 10:
        return [returns] * n_iter

    if block_len is None:
        block_len = _optimal_block_length(n)
    block_len = min(block_len, n)

    values = returns.values
    rng = np.random.RandomState(42)
    samples = []

    for _ in range(n_iter):
        idxs = []
        while len(idxs) < n:
            start = rng.randint(0, n)
            length = rng.geometric(1.0 / block_len) + 1
            for k in range(length):
                pos = (start + k) % n
                idxs.append(pos)
                if len(idxs) >= n:
                    break
        sample = values[np.array(idxs[:n])]
        samples.append(pd.Series(sample))

    return samples


def bootstrap_ci(
    returns: pd.Series,
    metric_fn: callable,
    n_iter: int = 1000,
    alpha: float = 0.05,
) -> tuple:
    """Compute bootstrap confidence interval for a given metric.

    Args:
        returns: Period return series.
        metric_fn: Function that takes a return Series and returns a scalar.
        n_iter: Number of bootstrap iterations.
        alpha: Significance level (0.05 → 95% CI).

    Returns:
        Tuple of (lower_bound, upper_bound).
    """
    samples = stationary_block_bootstrap(returns, n_iter)
    metrics = [metric_fn(s) for s in samples]
    metrics = np.array(metrics)
    lo = np.percentile(metrics, 100 * alpha / 2)
    hi = np.percentile(metrics, 100 * (1 - alpha / 2))
    return float(lo), float(hi)
