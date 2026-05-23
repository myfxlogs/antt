"""Alpha Pool orthogonalization — residual factors and redundancy detection."""

import numpy as np
import pandas as pd


def gram_schmidt_orthogonalize(
    new_factor: pd.Series,
    pool_factors: pd.DataFrame,
) -> pd.Series:
    """Orthogonalize a new factor against existing pool via Gram-Schmidt.

    Args:
        new_factor: Factor series to orthogonalize.
        pool_factors: DataFrame of existing pool factors (columns).

    Returns:
        Residual factor series (new_factor orthogonalized against pool).
    """
    common = new_factor.index.intersection(pool_factors.index)
    y = new_factor.loc[common].values.astype(float)
    X = pool_factors.loc[common].values.astype(float)

    y = y - np.nanmean(y)
    for j in range(X.shape[1]):
        xj = X[:, j]
        xj = xj - np.nanmean(xj)
        norm = np.dot(xj, xj)
        if norm > 1e-10:
            y = y - np.dot(y, xj) / norm * xj

    return pd.Series(y, index=common)


def pca_orthogonalize(
    new_factor: pd.Series,
    pool_factors: pd.DataFrame,
) -> pd.Series:
    """PCA-based orthogonalization — remove pool principal components.

    Args:
        new_factor: Factor series.
        pool_factors: DataFrame of pool factors.

    Returns:
        Residual after removing top PCA components.
    """
    common = new_factor.index.intersection(pool_factors.index)
    y = new_factor.loc[common].values.astype(float)
    X = pool_factors.loc[common].values.astype(float)

    # Simple PCA via covariance eigendecomposition
    X_centered = X - np.nanmean(X, axis=0)
    cov = np.cov(X_centered.T)
    eigvals, eigvecs = np.linalg.eigh(cov)
    # Project onto top components explaining 95% variance
    cumsum = np.cumsum(eigvals[::-1]) / np.sum(eigvals)
    n_components = max(1, np.searchsorted(cumsum, 0.95) + 1)
    top_vecs = eigvecs[:, -n_components:]

    # Remove pool components from new factor
    projection = X_centered @ top_vecs @ top_vecs.T
    # Regress y on projection
    beta = np.linalg.lstsq(projection, y, rcond=None)[0]
    residual = y - projection @ beta

    return pd.Series(residual, index=common)


def redundancy_check(
    factors: pd.DataFrame,
    threshold: float = 0.7,
) -> list:
    """Detect highly correlated factor pairs in a pool.

    Args:
        factors: DataFrame of factor values.
        threshold: Correlation threshold for redundancy flag.

    Returns:
        List of (factor_a, factor_b, correlation) tuples exceeding threshold.
    """
    corr = factors.corr()
    redundant = []
    cols = corr.columns
    for i in range(len(cols)):
        for j in range(i + 1, len(cols)):
            rho = abs(corr.iloc[i, j])
            if rho > threshold:
                redundant.append((cols[i], cols[j], round(float(rho), 4)))
    return redundant
