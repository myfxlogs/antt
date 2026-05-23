"""
Multi-factor linear combination with four weighting schemes.

Schemes: equal, IC-weighted, IR-weighted, risk-parity.
"""

import numpy as np
import pandas as pd


def combine_factors(
    factor_df: pd.DataFrame,
    forward_returns: pd.Series,
    weight_scheme: str = "equal",
    rolling_window: int = 252,
) -> tuple:
    """Combine multiple factors into a composite signal.

    Args:
        factor_df: DataFrame of factor values, columns are factor_ids, index=time.
        forward_returns: Series of forward returns (horizon=1) aligned with factor_df.
        weight_scheme: One of 'equal', 'ic', 'ir', 'risk_parity'.
        rolling_window: Rolling window size for weight estimation.

    Returns:
        Tuple of (composite_signal: pd.Series, weights_history: pd.DataFrame).
    """
    if factor_df.empty or forward_returns.empty:
        empty = pd.Series(dtype=float, index=factor_df.index)
        return empty, pd.DataFrame()

    common = factor_df.index.intersection(forward_returns.index)
    fv = factor_df.loc[common]
    ret = forward_returns.loc[common]

    n = len(fv)
    if n < rolling_window:
        # Not enough data — fall back to equal weight
        weights = pd.Series(1.0 / len(fv.columns), index=fv.columns)
        composite = (fv * weights).sum(axis=1)
        return composite, pd.DataFrame([weights.to_dict()], index=[fv.index[-1]])

    weights_history = []
    composite = pd.Series(np.nan, index=fv.index)

    for t in range(rolling_window, n):
        train_f = fv.iloc[t - rolling_window : t]
        train_r = ret.iloc[t - rolling_window : t]

        w = _compute_weights(train_f, train_r, weight_scheme)
        weights_history.append(w.to_dict())

        composite.iloc[t] = (fv.iloc[t] * w).sum()

    weights_df = pd.DataFrame(weights_history, index=fv.index[rolling_window:])
    return composite, weights_df


def _compute_weights(
    factor_values: pd.DataFrame,
    forward_returns: pd.Series,
    scheme: str,
) -> pd.Series:
    """Compute factor weights from a training window."""
    factor_ids = factor_values.columns
    n_factors = len(factor_ids)

    if scheme == "equal":
        return pd.Series(1.0 / n_factors, index=factor_ids)

    if scheme == "ic":
        ics = {}
        for fid in factor_ids:
            f = factor_values[fid].dropna()
            r = forward_returns.loc[f.index].dropna()
            common_idx = f.index.intersection(r.index)
            if len(common_idx) < 10:
                ics[fid] = 0.0
            else:
                ics[fid] = f.loc[common_idx].rank().corr(r.loc[common_idx].rank())
        ic_series = pd.Series(ics)
        ic_series = ic_series.clip(lower=0)  # Only long factors
        total = ic_series.sum()
        if total == 0:
            return pd.Series(1.0 / n_factors, index=factor_ids)
        return ic_series / total

    if scheme == "ir":
        irs = {}
        for fid in factor_ids:
            f = factor_values[fid].dropna()
            r = forward_returns.loc[f.index].dropna()
            common_idx = f.index.intersection(r.index)
            if len(common_idx) < 20:
                irs[fid] = 0.0
            else:
                ic_series_rolling = []
                for i in range(len(common_idx) - 10):
                    ic = (
                        f.iloc[i : i + 10].rank().corr(r.iloc[i : i + 10].rank())
                    )
                    ic_series_rolling.append(ic)
                ic_arr = np.array(ic_series_rolling)
                irs[fid] = ic_arr.mean() / ic_arr.std() if ic_arr.std() > 0 else 0.0
        ir_series = pd.Series(irs).clip(lower=0)
        total = ir_series.sum()
        if total == 0:
            return pd.Series(1.0 / n_factors, index=factor_ids)
        return ir_series / total

    if scheme == "risk_parity":
        # Risk parity: w_i ∝ 1 / σ(factor_i)
        vols = factor_values.std()
        vols = vols.replace(0, np.nan)
        inv_vol = 1.0 / vols
        total = inv_vol.sum()
        if pd.isna(total) or total == 0:
            return pd.Series(1.0 / n_factors, index=factor_ids)
        return inv_vol / total

    # Default: equal
    return pd.Series(1.0 / n_factors, index=factor_ids)
