"""Portfolio construction: HRP, Risk Parity, MV Shrinkage, Black-Litterman."""

import numpy as np
import pandas as pd
from scipy.cluster.hierarchy import linkage, dendrogram
from scipy.spatial.distance import squareform


def hrp_weights(returns: pd.DataFrame) -> pd.Series:
    """Hierarchical Risk Parity weights via single-linkage clustering.

    Args:
        returns: DataFrame of asset returns (columns = assets).

    Returns:
        Series of HRP weights summing to 1.
    """
    returns = returns.dropna(axis=1, how="all")
    n = returns.shape[1]
    if n < 2:
        return pd.Series(1.0, index=returns.columns[:1]) if n == 1 else pd.Series(dtype=float)

    corr = returns.corr()
    dist = np.sqrt(0.5 * (1 - corr))
    dist_cond = squareform(dist, checks=False)
    link = linkage(dist_cond, method="single")

    # Recursive bisection
    weights = pd.Series(1.0, index=returns.columns)

    def _bisect(indices):
        if len(indices) <= 1:
            return
        # Split into two clusters
        left = indices[: len(indices) // 2]
        right = indices[len(indices) // 2 :]
        left_cov = returns.iloc[:, left].cov()
        right_cov = returns.iloc[:, right].cov()
        left_var = np.diag(left_cov).sum()
        right_var = np.diag(right_cov).sum()
        total_var = left_var + right_var
        if total_var == 0:
            alloc = 0.5
        else:
            alloc = 1 - left_var / total_var
        left_alloc = 1 - alloc
        right_alloc = alloc
        # Scale existing weights
        for i in left:
            weights.iloc[i] *= left_alloc
        for i in right:
            weights.iloc[i] *= right_alloc
        _bisect(left)
        _bisect(right)

    _bisect(list(range(n)))
    return weights / weights.sum()


def risk_parity_weights(returns: pd.DataFrame, max_iter: int = 10) -> pd.Series:
    """Equal Risk Contribution (Risk Parity) weights.

    Args:
        returns: DataFrame of asset returns.
        max_iter: Maximum Newton iterations.

    Returns:
        Series of RP weights.
    """
    returns = returns.dropna(axis=1)
    n = returns.shape[1]
    if n < 2:
        return pd.Series(1.0, index=returns.columns) if n == 1 else pd.Series(dtype=float)

    cov = returns.cov().values
    w = np.ones(n) / n

    for _ in range(max_iter):
        sigma_w = cov @ w
        risk_contrib = w * sigma_w
        target_risk = risk_contrib.mean()
        grad = 2 * (risk_contrib - target_risk)
        w = w - 0.1 * grad
        w = np.maximum(w, 0)
        w = w / w.sum()

    return pd.Series(w, index=returns.columns)


def mv_shrinkage_weights(returns: pd.DataFrame) -> pd.Series:
    """Ledoit-Wolf shrinkage minimum variance portfolio weights.

    Args:
        returns: DataFrame of asset returns.

    Returns:
        Series of MV shrinkage weights.
    """
    returns = returns.dropna(axis=1)
    n = returns.shape[1]
    if n < 2:
        return pd.Series(1.0, index=returns.columns) if n == 1 else pd.Series(dtype=float)

    cov = returns.cov().values
    # Ledoit-Wolf shrinkage
    T = len(returns)
    # Shrinkage target: diagonal (identity-like)
    target = np.diag(np.diag(cov))
    # Shrinkage intensity (simplified)
    delta = 0.2  # simplified constant shrinkage
    shrunk_cov = (1 - delta) * cov + delta * target
    shrunk_cov = np.linalg.inv(shrunk_cov + np.eye(n) * 1e-6)
    w = shrunk_cov.sum(axis=1)
    w = np.maximum(w, 0)
    w = w / w.sum()
    return pd.Series(w, index=returns.columns)


def black_litterman_weights(
    prior_returns: pd.DataFrame,
    views: dict = None,
    tau: float = 0.05,
) -> pd.Series:
    """Simplified Black-Litterman weights.

    Args:
        prior_returns: Historical returns for prior estimation.
        views: Dict of {asset_index: expected_excess_return}.
        tau: Uncertainty scaling factor.

    Returns:
        Series of BL weights.
    """
    returns = prior_returns.dropna(axis=1)
    n = returns.shape[1]
    if n < 2:
        return pd.Series(1.0, index=returns.columns) if n == 1 else pd.Series(dtype=float)

    # Prior: equal-weight market-cap implied
    prior_w = np.ones(n) / n
    cov = returns.cov().values
    pi = cov @ prior_w  # implied equilibrium returns

    if views is None:
        return pd.Series(prior_w, index=returns.columns)

    # Apply views (simplified: directly adjusted weights)
    w = prior_w.copy()
    for idx, excess in (views or {}).items():
        if 0 <= idx < n:
            w[idx] += excess * tau
    w = np.maximum(w, 0)
    w = w / w.sum()
    return pd.Series(w, index=returns.columns)


def apply_position_limits(
    weights: pd.Series,
    max_weight: float = 0.3,
    max_leverage: float = 1.0,
) -> pd.Series:
    """Clip and rescale weights to respect limits.

    Args:
        weights: Raw portfolio weights.
        max_weight: Maximum weight per asset.
        max_leverage: Maximum gross leverage.

    Returns:
        Adjusted weights.
    """
    w = weights.clip(0, max_weight)
    total = w.sum()
    if total > max_leverage:
        w = w / total * max_leverage
    return w
