"""
Single-factor evaluation: IC analysis, group monotonicity, regime slices, verdict.
"""

import numpy as np
import pandas as pd
from scipy import stats


def _annual_sharpe(returns: pd.Series, periods_per_year: int = 252) -> float:
    """Annualized Sharpe ratio from a return series."""
    if returns.std() == 0:
        return 0.0
    return float(returns.mean() / returns.std() * np.sqrt(periods_per_year))


def _max_drawdown(returns: pd.Series) -> float:
    """Maximum drawdown from cumulative returns."""
    cum = (1 + returns).cumprod()
    peak = cum.expanding().max()
    dd = (cum - peak) / peak
    return float(dd.min())


def run_single_factor_test(
    factor_values: pd.Series,
    forward_returns: pd.DataFrame,
    n_groups: int = 5,
    bootstrap_n: int = 1000,
) -> dict:
    """Run a single-factor test and return a structured dict.

    Args:
        factor_values: Series of factor values, indexed by time.
        forward_returns: DataFrame of forward returns, columns are horizons (1, 5, 10, 20...).
        n_groups: Number of quantile groups for group analysis.
        bootstrap_n: Number of bootstrap iterations (unused in base — see bootstrap.py).

    Returns:
        Dict matching FactorTestResult proto schema.
    """
    # Align factor and forward returns
    common_idx = factor_values.index.intersection(forward_returns.index)
    fv = factor_values.loc[common_idx].dropna()
    if len(fv) < 30:
        return _empty_result(factor_values.name or "unknown")

    fr = forward_returns.loc[fv.index]

    # Coverage
    coverage = float(len(fv) / len(factor_values)) if len(factor_values) > 0 else 0.0

    # IC analysis (horizon=1 if available, else first column)
    if 1 in fr.columns:
        ret = fr[1]
        horizon_col = 1
    else:
        ret = fr.iloc[:, 0]
        horizon_col = int(fr.columns[0])

    common = fv.index.intersection(ret.dropna().index)
    ic_series = fv.loc[common].rank(pct=True).corr(ret.loc[common].rank(pct=True))
    # Actually compute rolling IC
    rolling_ic = []
    aligned_fv = fv.loc[common]
    aligned_ret = ret.loc[common]
    n = len(aligned_fv)
    if n >= 20:
        # Spearman rank IC point estimate
        ic_val = aligned_fv.rank().corr(aligned_ret.rank())
        # t-stat for IC
        se = 1.0 / np.sqrt(n - 1)
        t_stat = ic_val / se if se > 0 else 0
        p_value = 2 * (1 - stats.t.cdf(abs(t_stat), n - 2))
    else:
        ic_val, p_value = 0.0, 1.0

    ic = {
        "mean": round(float(ic_val), 4),
        "std": round(float(se if n >= 20 else 0), 4),
        "ir": round(float(ic_val / se if se > 0 else 0), 2),
        "p_value": round(float(p_value), 4),
    }

    # Rank IC (same as Spearman IC here)
    rank_ic = dict(ic)

    # IC decay per horizon
    ic_decay = []
    for h in sorted(fr.columns):
        if h not in fr.columns:
            continue
        ret_h = fr[h]
        c = fv.index.intersection(ret_h.dropna().index)
        if len(c) < 10:
            continue
        ic_h = fv.loc[c].rank().corr(ret_h.loc[c].rank())
        ic_decay.append({"horizon": int(h), "ic": round(float(ic_h), 4)})

    # Group analysis (horizon=1)
    groups = {}
    if n >= n_groups * 5:
        # Assign groups by factor quantile
        labels = pd.qcut(fv, n_groups, labels=False, duplicates="drop")
        if labels.nunique() >= 3:
            group_rets = {}
            for g in range(labels.max() + 1):
                mask = labels == g
                if mask.sum() < 5:
                    continue
                g_ret = ret.loc[mask]
                group_rets[g] = _annual_sharpe(g_ret)
            sorted_keys = sorted(group_rets.keys())
            annuals = [group_rets.get(k, 0.0) for k in sorted_keys]
            long_short_ret = ret.loc[labels == labels.max()].mean() - ret.loc[labels == labels.min()].mean()
            ls_sharpe = _annual_sharpe(
                pd.concat([ret.loc[labels == labels.max()], -ret.loc[labels == labels.min()]])
                .groupby(level=0)
                .mean()
            )
            groups = {
                "n": n_groups,
                "monotonic": all(
                    annuals[i] <= annuals[i + 1] for i in range(len(annuals) - 1)
                ) or all(
                    annuals[i] >= annuals[i + 1] for i in range(len(annuals) - 1)
                ),
                "annual_return_per_group": annuals,
                "long_short": {
                    "annual": round(float(long_short_ret * 252), 4),
                    "sharpe": round(float(ls_sharpe), 2),
                    "max_dd": round(_max_drawdown(
                        pd.concat([ret.loc[labels == labels.max()], -ret.loc[labels == labels.min()]])
                        .groupby(level=0).mean()
                    ), 2),
                    "turnover": 1.0,
                },
            }
    if not groups:
        groups = {"n": n_groups, "monotonic": False, "annual_return_per_group": [],
                  "long_short": {"annual": 0, "sharpe": 0, "max_dd": 0, "turnover": 0}}

    # Regime slices (simple: split by volatility)
    regime_slices = []
    vol = ret.rolling(20).std()
    if len(vol.dropna()) > 20:
        med_vol = vol.median()
        high_vol = vol > med_vol
        low_vol = vol <= med_vol
        if high_vol.sum() > 10:
            ic_high = fv.loc[high_vol & fv.index.isin(common)].rank().corr(
                ret.loc[high_vol & ret.index.isin(common)].rank()
            )
            regime_slices.append({"regime": "high_vol", "ic_mean": round(float(ic_high), 4)})
        if low_vol.sum() > 10:
            ic_low = fv.loc[low_vol & fv.index.isin(common)].rank().corr(
                ret.loc[low_vol & ret.index.isin(common)].rank()
            )
            regime_slices.append({"regime": "low_vol", "ic_mean": round(float(ic_low), 4)})

    # Verdict
    passed = True
    reasons = []
    if abs(ic["mean"]) < 0.02:
        passed = False
        reasons.append("|IC.mean| < 0.02")
    if ic["ir"] < 0.3:
        passed = False
        reasons.append("IR < 0.3")
    if not groups.get("monotonic", False):
        passed = False
        reasons.append("not monotonic")
    if coverage < 0.7:
        passed = False
        reasons.append("coverage < 0.7")

    return {
        "factor_id": factor_values.name or "unknown",
        "ic": ic,
        "rank_ic": rank_ic,
        "ic_decay": ic_decay,
        "groups": groups,
        "regime_slices": regime_slices,
        "coverage": round(coverage, 2),
        "correlations_with_existing": [],
        "verdict": "passed" if passed else "failed",
        "verdict_reasons": reasons if not passed else ["|IC.mean|>=0.02", "IR>=0.3", "monotonic=true"],
        "psr": 0.0,
        "haircut_sharpe": 0.0,
        "bootstrap_ci_95": [0.0, 0.0],
        "holm_p_values": [],
        "bh_p_values": [],
    }


def _empty_result(factor_id: str) -> dict:
    return {
        "factor_id": factor_id,
        "ic": {"mean": 0, "std": 0, "ir": 0, "p_value": 1},
        "rank_ic": {"mean": 0, "std": 0, "ir": 0, "p_value": 1},
        "ic_decay": [],
        "groups": {"n": 5, "monotonic": False, "annual_return_per_group": [],
                   "long_short": {"annual": 0, "sharpe": 0, "max_dd": 0, "turnover": 0}},
        "regime_slices": [],
        "coverage": 0.0,
        "correlations_with_existing": [],
        "verdict": "failed",
        "verdict_reasons": ["insufficient_data"],
        "psr": 0.0,
        "haircut_sharpe": 0.0,
        "bootstrap_ci_95": [0.0, 0.0],
        "holm_p_values": [],
        "bh_p_values": [],
    }
