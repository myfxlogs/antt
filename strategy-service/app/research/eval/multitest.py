"""
Multiple-testing correction methods.

Provides Holm-Bonferroni, Benjamini-Hochberg (FDR), and a simplified
Romano-Wolf step-down procedure.
"""

import numpy as np


def holm_bonferroni(
    p_values: list,
    alpha: float = 0.05,
) -> list:
    """Holm-Bonferroni step-down procedure.

    Args:
        p_values: List of p-values.
        alpha: Family-wise error rate.

    Returns:
        List of bool (True = reject null, False = fail to reject).
    """
    n = len(p_values)
    if n == 0:
        return []
    p_sorted = sorted(enumerate(p_values), key=lambda x: x[1])
    decisions = [False] * n
    for rank, (idx, p) in enumerate(p_sorted, start=1):
        adjusted_alpha = alpha / (n - rank + 1)
        if p <= adjusted_alpha:
            decisions[idx] = True
        else:
            break
    return decisions


def benjamini_hochberg(
    p_values: list,
    alpha: float = 0.05,
) -> list:
    """Benjamini-Hochberg FDR control.

    Args:
        p_values: List of p-values.
        alpha: False discovery rate.

    Returns:
        List of bool (True = reject null).
    """
    n = len(p_values)
    if n == 0:
        return []
    p_sorted = sorted(enumerate(p_values), key=lambda x: x[1])
    decisions = [False] * n
    max_reject_rank = 0
    for rank, (idx, p) in enumerate(p_sorted, start=1):
        threshold = alpha * rank / n
        if p <= threshold:
            max_reject_rank = rank
        else:
            break
    for rank, (idx, _) in enumerate(p_sorted, start=1):
        if rank <= max_reject_rank:
            decisions[idx] = True
    return decisions


def romano_wolf(
    bootstrap_samples: np.ndarray,
    test_statistics: np.ndarray,
    alpha: float = 0.05,
) -> list:
    """Simplified Romano-Wolf step-down procedure.

    Args:
        bootstrap_samples: Array of shape (n_iter, n_tests) of bootstrap
                          test statistics under the joint null.
        test_statistics: Array of shape (n_tests,) observed test statistics.
        alpha: Family-wise error rate.

    Returns:
        List of bool (True = reject null).
    """
    n_tests = len(test_statistics)
    if n_tests == 0:
        return []

    test_statistics = np.asarray(test_statistics)
    bootstrap_samples = np.asarray(bootstrap_samples)
    n_iter = bootstrap_samples.shape[0]

    # Order by test statistic magnitude (descending)
    order = np.argsort(-test_statistics)
    decisions = [False] * n_tests

    for rank, idx in enumerate(order):
        if rank == 0:
            max_t_dist = np.max(bootstrap_samples, axis=1)
        else:
            # Remove rejected hypotheses from bootstrap max
            rejected_mask = np.array(decisions)
            if rejected_mask.any():
                remaining = bootstrap_samples[:, ~np.array(decisions)]
                max_t_dist = np.max(remaining, axis=1) if remaining.shape[1] > 0 else np.full(n_iter, -np.inf)
            else:
                max_t_dist = np.max(bootstrap_samples, axis=1)

        critical_value = np.percentile(max_t_dist, 100 * (1 - alpha))
        if test_statistics[idx] > critical_value:
            decisions[idx] = True
        else:
            break  # Step-down: stop on first non-rejection

    return decisions
