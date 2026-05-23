"""
Probabilistic Sharpe Ratio (PSR) and Haircut Sharpe Ratio.

References:
    Bailey & López de Prado (2012), "The Sharpe Ratio Efficient Frontier"
    López de Prado (2019), "Advances in Financial Machine Learning"
"""

import numpy as np
import pandas as pd
from scipy import stats


def probabilistic_sharpe_ratio(
    returns: pd.Series,
    sr_benchmark: float = 0.0,
    periods_per_year: int = 252,
) -> float:
    """Compute Probabilistic Sharpe Ratio (PSR).

    PSR = Prob[SR > sr_benchmark], incorporating skewness and kurtosis.

    Args:
        returns: Period return series.
        sr_benchmark: Benchmark Sharpe ratio to test against.
        periods_per_year: Number of periods in a year.

    Returns:
        PSR value in [0, 1].
    """
    returns = returns.dropna()
    n = len(returns)
    if n < 3:
        return 0.0

    sr_observed = returns.mean() / returns.std() * np.sqrt(periods_per_year) if returns.std() > 0 else 0.0
    skew = returns.skew()
    kurt = returns.kurtosis()

    # PSR formula: see Bailey & López de Prado
    numerator = (sr_observed - sr_benchmark) * np.sqrt(n - 1)
    denominator = np.sqrt(
        1
        - skew * sr_observed
        + (kurt - 1) / 4 * sr_observed**2
    )
    if denominator <= 0:
        return 0.0

    z_stat = numerator / denominator
    return float(stats.norm.cdf(z_stat))


def haircut_sharpe(
    returns: pd.Series,
    n_trials: int,
    periods_per_year: int = 252,
) -> float:
    """Compute Haircut Sharpe Ratio.

    Haircut SR adjusts for multiple testing by discounting the observed
    Sharpe ratio based on the number of independent trials.

    Args:
        returns: Period return series.
        n_trials: Number of independent trials (hypothesis counter).
        periods_per_year: Number of periods in a year.

    Returns:
        Haircut Sharpe ratio.
    """
    returns = returns.dropna()
    if len(returns) < 3 or n_trials <= 1:
        sr = returns.mean() / returns.std() * np.sqrt(periods_per_year) if returns.std() > 0 else 0.0
        return float(sr)

    sr_observed = returns.mean() / returns.std() * np.sqrt(periods_per_year) if returns.std() > 0 else 0.0
    # Haircut: SR / (1 + log(n_trials) * decay_factor)
    # decay_factor = 0.1 is a reasonable default
    decay_factor = 0.1
    haircut = sr_observed / (1.0 + np.log(float(n_trials)) * decay_factor)
    return float(haircut)
