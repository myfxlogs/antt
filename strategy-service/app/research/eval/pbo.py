"""
Probability of Backtest Overfitting (PBO).

Reference: Bailey, Borwein, López de Prado, & Zhu (2017),
"Pseudo-Mathematics and Financial Charlatanism"
"""

import numpy as np
import pandas as pd


def compute_pbo(
    returns_matrix: np.ndarray,
    metric_fn: callable,
    n_bootstrap: int = 1000,
    seed: int = 42,
) -> float:
    """Compute Probability of Backtest Overfitting.

    Args:
        returns_matrix: Array of shape (n_periods, n_strategies) or
                       List of strategy return arrays.
        metric_fn: Function mapping (returns_array) -> scalar metric.
        n_bootstrap: Number of bootstrap iterations.
        seed: Random seed.

    Returns:
        PBO estimate in [0, 1]. Values > 0.5 suggest overfitting.
    """
    if isinstance(returns_matrix, list):
        # Pad to equal length
        max_len = max(len(r) for r in returns_matrix)
        arr = np.full((max_len, len(returns_matrix)), np.nan)
        for i, r in enumerate(returns_matrix):
            arr[-len(r) :, i] = r
        returns_matrix = arr

    returns_matrix = np.asarray(returns_matrix)
    n_periods, n_strategies = returns_matrix.shape
    if n_strategies < 2:
        return 0.0

    # In-sample: all periods
    is_metrics = np.array([metric_fn(returns_matrix[:, i]) for i in range(n_strategies)])
    is_rank = np.argsort(np.argsort(-is_metrics))  # Best = rank 0

    rng = np.random.RandomState(seed)

    # Out-of-sample: bootstrap IS vs OOS
    oos_better_count = 0
    for _ in range(n_bootstrap):
        oos_idx = rng.choice(n_periods, size=n_periods // 2, replace=False)
        is_idx = np.setdiff1d(np.arange(n_periods), oos_idx)

        is_m = np.array([metric_fn(returns_matrix[is_idx, i]) for i in range(n_strategies)])
        oos_m = np.array([metric_fn(returns_matrix[oos_idx, i]) for i in range(n_strategies)])

        # Best IS strategy
        best_is = np.argmax(is_m)
        # Its OOS rank (lower = better OOS)
        oos_rank = np.sum(oos_m > oos_m[best_is])

        # PBO logic: if best IS has worse OOS than median, count it
        median_oos_rank = n_strategies // 2
        if oos_rank > median_oos_rank:
            oos_better_count += 1

    return float(oos_better_count / n_bootstrap)


def logit_pbo(
    returns: pd.Series,
    n_trials: int,
    sr_threshold: float = 1.0,
) -> float:
    """Simplified PBO estimate based on IS Sharpe and trial count.

    Uses the logit model from López de Prado & Bailey (2014).

    Args:
        returns: IS period returns.
        n_trials: Number of independent trials.
        sr_threshold: Expected Sharpe under null.

    Returns:
        PBO estimate in [0, 1].
    """
    returns = returns.dropna()
    n = len(returns)
    if n < 10 or n_trials <= 1:
        return 0.0

    sr = returns.mean() / returns.std() * np.sqrt(252) if returns.std() > 0 else 0.0

    # Expected maximum SR under null (multiple testing)
    e_max = np.sqrt(2 * np.log(n_trials))
    # Variance of max SR
    var_max = 1.0 - (np.log(np.log(n_trials)) + np.log(4 * np.pi)) / (2 * np.log(n_trials))

    # PBO via logit
    z = (sr - e_max) / np.sqrt(var_max)
    pbo = 1.0 / (1.0 + np.exp(z))
    return float(pbo)
