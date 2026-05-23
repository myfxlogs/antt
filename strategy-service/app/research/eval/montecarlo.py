"""Monte Carlo path simulation via block bootstrap."""

import numpy as np
import pandas as pd


def montecarlo_paths(
    returns: pd.Series,
    n_paths: int = 10000,
    horizon: int = 252,
    block_len: int = None,
    seed: int = 42,
) -> pd.DataFrame:
    """Generate Monte Carlo return paths via stationary block bootstrap.

    Args:
        returns: Historical period return series.
        n_paths: Number of Monte Carlo paths.
        horizon: Number of periods per path (e.g., 252 for one year).
        block_len: Block length for bootstrap (auto if None).
        seed: Random seed.

    Returns:
        DataFrame of shape (horizon, n_paths) with cumulative return paths.
    """
    returns = returns.dropna()
    n = len(returns)
    if n < 10:
        return pd.DataFrame()

    if block_len is None:
        block_len = max(5, int(np.sqrt(n)))

    rng = np.random.RandomState(seed)
    values = returns.values

    paths = np.zeros((horizon, n_paths))
    for p in range(n_paths):
        idxs = []
        while len(idxs) < horizon:
            start = rng.randint(0, n)
            length = rng.geometric(1.0 / block_len) + 1
            for k in range(int(length)):
                idxs.append((start + k) % n)
                if len(idxs) >= horizon:
                    break
        paths[:, p] = values[np.array(idxs[:horizon])]

    cum_paths = (1.0 + paths).cumprod(axis=0)
    return pd.DataFrame(cum_paths)


def montecarlo_drawdown_distribution(
    returns: pd.Series,
    n_paths: int = 10000,
    horizon: int = 252,
    seed: int = 42,
) -> np.ndarray:
    """Compute drawdown distribution from Monte Carlo paths.

    Args:
        returns: Historical returns.
        n_paths: Number of paths.
        horizon: Path horizon.
        seed: Random seed.

    Returns:
        1-D numpy array of max drawdown values per path.
    """
    cum_paths = montecarlo_paths(returns, n_paths, horizon, seed=seed)
    if cum_paths.empty:
        return np.zeros(n_paths)

    dd_dist = np.zeros(n_paths)
    for p in range(cum_paths.shape[1]):
        path = cum_paths.iloc[:, p].values
        peak = np.maximum.accumulate(path)
        dd = (path - peak) / peak
        dd_dist[p] = dd.min()

    return dd_dist


def montecarlo_sharpe_distribution(
    returns: pd.Series,
    n_paths: int = 10000,
    horizon: int = 252,
    periods_per_year: int = 252,
    seed: int = 42,
) -> np.ndarray:
    """Compute Sharpe distribution from Monte Carlo paths.

    Args:
        returns: Historical returns.
        n_paths: Number of paths.
        horizon: Path horizon.
        periods_per_year: Annualization factor.
        seed: Random seed.

    Returns:
        1-D numpy array of annualized Sharpe values per path.
    """
    cum_paths = montecarlo_paths(returns, n_paths, horizon, seed=seed)
    if cum_paths.empty:
        return np.zeros(n_paths)

    sharpe_dist = np.zeros(n_paths)
    for p in range(cum_paths.shape[1]):
        path_returns = cum_paths.iloc[:, p].pct_change().dropna()
        if path_returns.std() > 0:
            sharpe_dist[p] = path_returns.mean() / path_returns.std() * np.sqrt(periods_per_year)

    return sharpe_dist
