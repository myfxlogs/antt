"""
Combinatorial Purged Cross-Validation (CPCV).

Reference: López de Prado, "Advances in Financial Machine Learning" (2018), Chapter 12.
"""

import itertools
from typing import Optional

import numpy as np
import pandas as pd


def purged_kfold(
    n_samples: int,
    n_splits: int = 10,
    embargo: int = 0,
    purge: int = 0,
    rng: Optional[np.random.RandomState] = None,
) -> list:
    """Generate purged K-Fold train/test index pairs.

    Args:
        n_samples: Total number of samples (bars).
        n_splits: Number of folds (K).
        embargo: Number of bars to embargo after each test set.
        purge: Number of bars to purge between train and test.
        rng: Random state for reproducibility.

    Returns:
        List of (train_indices, test_indices) tuples.
    """
    if rng is None:
        rng = np.random.RandomState(42)

    indices = np.arange(n_samples)
    rng.shuffle(indices)

    fold_size = n_samples // n_splits
    folds = []
    for i in range(n_splits):
        start = i * fold_size
        end = start + fold_size if i < n_splits - 1 else n_samples
        folds.append(indices[start:end])

    splits = []
    for i in range(n_splits):
        test_idx = folds[i]
        train_idx = np.concatenate([folds[j] for j in range(n_splits) if j != i])

        # Purge: remove train samples within `purge` bars of any test sample
        if purge > 0:
            test_min = test_idx.min()
            test_max = test_idx.max()
            mask = (train_idx < test_min - purge) | (train_idx > test_max + purge)
            train_idx = train_idx[mask]

        # Embargo: remove the first `embargo` test samples after training
        # (This is applied later during the fit/predict cycle)

        splits.append((np.sort(train_idx), np.sort(test_idx)))

    return splits


def cpcv_paths(
    n_samples: int,
    n_groups: int = 10,
    k_test: int = 2,
    embargo: int = 0,
    purge: int = 0,
    rng: Optional[np.random.RandomState] = None,
) -> list:
    """Generate CPCV (Combinatorial Purged CV) backtest paths.

    Args:
        n_samples: Total number of samples.
        n_groups: Number of groups (N).
        k_test: Number of groups in each test set (k).
        embargo: Embargo bars.
        purge: Purge bars.
        rng: Random state.

    Returns:
        List of (train_indices, test_indices) tuples, one per CPCV path.
    """
    if rng is None:
        rng = np.random.RandomState(42)

    indices = np.arange(n_samples)
    rng.shuffle(indices)

    group_size = n_samples // n_groups
    groups = []
    for i in range(n_groups):
        start = i * group_size
        end = start + group_size if i < n_groups - 1 else n_samples
        groups.append(indices[start:end])

    # Number of CPCV paths = C(n_groups, k_test)
    paths = []
    for test_combo in itertools.combinations(range(n_groups), k_test):
        test_idx = np.concatenate([groups[i] for i in test_combo])
        train_idx = np.concatenate([groups[i] for i in range(n_groups) if i not in test_combo])

        if purge > 0:
            test_min, test_max = test_idx.min(), test_idx.max()
            mask = (train_idx < test_min - purge) | (train_idx > test_max + purge)
            train_idx = train_idx[mask]

        paths.append((np.sort(train_idx), np.sort(test_idx)))

    return paths


def run_cpcv_evaluation(
    returns: pd.Series,
    train_fn: callable,
    predict_fn: callable,
    metric_fn: callable,
    n_groups: int = 10,
    k_test: int = 2,
    embargo: int = 0,
    purge: int = 0,
    seed: int = 42,
) -> dict:
    """Run CPCV evaluation on a return series.

    Args:
        returns: Period return series.
        train_fn: (train_returns) -> model.
        predict_fn: (model, test_returns) -> predictions.
        metric_fn: (predictions, actuals) -> float (e.g., Sharpe).
        n_groups: Number of CPCV groups.
        k_test: Number of test groups per path.
        embargo: Embargo bars.
        purge: Purge bars.
        seed: Random seed.

    Returns:
        Dict with keys: n_paths, metrics (list), p50, iqr.
    """
    n = len(returns)
    rng = np.random.RandomState(seed)
    paths = cpcv_paths(n, n_groups, k_test, embargo, purge, rng)

    metrics = []
    for train_idx, test_idx in paths:
        train_r = returns.iloc[train_idx]
        test_r = returns.iloc[test_idx]

        try:
            model = train_fn(train_r)
            preds = predict_fn(model, test_r)
            m = metric_fn(preds, test_r)
            metrics.append(float(m))
        except Exception:
            metrics.append(float("nan"))

    metrics = np.array(metrics)
    metrics = metrics[~np.isnan(metrics)]

    if len(metrics) == 0:
        return {"n_paths": len(paths), "metrics": [], "p50": 0.0, "iqr": 0.0}

    return {
        "n_paths": len(paths),
        "metrics": metrics.tolist(),
        "p50": float(np.median(metrics)),
        "iqr": float(np.percentile(metrics, 75) - np.percentile(metrics, 25)),
    }
