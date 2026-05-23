"""Historical scenario stress testing."""

import numpy as np
import pandas as pd


# Built-in stress scenario library
STRESS_SCENARIOS = {
    "2008_GFC": {
        "name": "2008 Global Financial Crisis",
        "start": "2008-09-01",
        "end": "2009-03-31",
        "description": "Lehman collapse, credit freeze, equity crash, VIX > 80.",
        "fx_impact": {"EURUSD": -0.15, "GBPUSD": -0.25, "USDJPY": -0.10},
    },
    "2015_SNB": {
        "name": "2015 SNB De-peg",
        "start": "2015-01-15",
        "end": "2015-01-31",
        "description": "Swiss National Bank removes EURCHF floor; CHF surges 20% intraday.",
        "fx_impact": {"EURCHF": -0.20, "USDCHF": -0.18},
    },
    "2020_COVID": {
        "name": "2020 COVID-19 Crash",
        "start": "2020-02-20",
        "end": "2020-03-23",
        "description": "Pandemic-driven liquidation; VIX > 82, circuit breakers triggered.",
        "fx_impact": {"EURUSD": -0.05, "GBPUSD": -0.12, "AUDUSD": -0.18},
    },
    "2022_LDI": {
        "name": "2022 UK LDI Crisis",
        "start": "2022-09-20",
        "end": "2022-10-15",
        "description": "UK gilt market dysfunction, pension LDI margin calls, GBP flash crash.",
        "fx_impact": {"GBPUSD": -0.08},
    },
    "2024_JPY": {
        "name": "2024 JPY Intervention",
        "start": "2024-04-29",
        "end": "2024-05-06",
        "description": "MOF intervenes to support JPY; USDJPY swings 5 figures intra-week.",
        "fx_impact": {"USDJPY": -0.05},
    },
}


def apply_stress_scenario(
    returns: pd.Series,
    scenario: dict,
    severity: float = 1.0,
) -> pd.Series:
    """Apply a stress scenario to a return series.

    Args:
        returns: Original period return series.
        scenario: Scenario dict with 'vol_mult' and 'shift' keys.
        severity: Multiplier on scenario impact (default 1.0).

    Returns:
        Stressed return series.
    """
    returns = returns.dropna()
    vol_mult = scenario.get("vol_mult", 1.0) * severity
    shift = scenario.get("shift", 0.0) * severity

    mean_ret = returns.mean()
    scaled = (returns - mean_ret) * max(vol_mult, 0.1) + mean_ret + shift
    return scaled


def run_all_stress_tests(
    returns: pd.Series,
    periods_per_year: int = 252,
) -> list:
    """Run all built-in stress scenarios against a return series.

    Args:
        returns: Period return series.
        periods_per_year: Annualization factor.

    Returns:
        List of dicts with keys: name, max_dd, sharpe, vol_change.
    """
    results = []
    for key, scenario in STRESS_SCENARIOS.items():
        stressed = apply_stress_scenario(returns, scenario)
        if len(stressed) < 10:
            continue
        sharpe = _annual_sharpe(stressed, periods_per_year)
        max_dd = _max_drawdown(stressed)
        orig_sharpe = _annual_sharpe(returns, periods_per_year)
        results.append({
            "name": key,
            "max_dd": round(max_dd, 4),
            "sharpe": round(sharpe, 4),
            "sharpe_change": round(sharpe - orig_sharpe, 4),
            "scenario_name": scenario["name"],
        })
    return results


def _annual_sharpe(returns: pd.Series, periods: int = 252) -> float:
    if returns.std() == 0:
        return 0.0
    return float(returns.mean() / returns.std() * np.sqrt(periods))


def _max_drawdown(returns: pd.Series) -> float:
    cum = (1.0 + returns).cumprod()
    peak = cum.expanding().max()
    dd = (cum - peak) / peak
    return float(dd.min())
