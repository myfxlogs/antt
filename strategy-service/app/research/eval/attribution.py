"""Style factor attribution."""

import numpy as np
import pandas as pd
from sklearn.linear_model import LinearRegression


def style_factor_attribution(
    strategy_returns: pd.Series,
    style_returns: pd.DataFrame,
) -> dict:
    """OLS regression of strategy returns on style factors.

    Args:
        strategy_returns: Period returns of the strategy.
        style_returns: DataFrame of style factor returns.
            Expected columns: Carry, Momentum, Value, Volatility, Trend.

    Returns:
        Dict with keys: alpha (annualized), betas (dict), r_squared, residual_vol.
    """
    strategy_returns = strategy_returns.dropna()
    common = strategy_returns.index.intersection(style_returns.index)
    y = strategy_returns.loc[common].values.reshape(-1, 1)
    X = style_returns.loc[common].fillna(0).values

    if len(y) < 10 or X.shape[1] == 0:
        return {"alpha": 0.0, "betas": {}, "r_squared": 0.0, "residual_vol": 0.0}

    model = LinearRegression().fit(X, y)
    y_pred = model.predict(X)
    residuals = y.ravel() - y_pred.ravel()

    betas = dict(zip(style_returns.columns, model.coef_.ravel()))
    alpha = float(np.mean(residuals) * 252)  # annualized
    r_squared = float(model.score(X, y))
    residual_vol = float(np.std(residuals) * np.sqrt(252))

    return {
        "alpha": round(alpha, 4),
        "betas": {k: round(v, 4) for k, v in betas.items()},
        "r_squared": round(r_squared, 4),
        "residual_vol": round(residual_vol, 4),
    }
