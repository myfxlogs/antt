"""Execution simulation with Almgren-Chriss, sqrt, and constant slippage models."""

import numpy as np
import pandas as pd


def const_slippage(order_size: float, slippage_bps: float = 1.0) -> float:
    """Constant slippage in bps."""
    return abs(order_size) * slippage_bps / 10000.0


def sqrt_slippage(order_size: float, daily_vol: float, daily_volume: float) -> float:
    """Square-root market impact model."""
    if daily_volume <= 0:
        return 0.0
    participation = abs(order_size) / daily_volume
    return daily_vol * np.sqrt(participation)


def almgren_chriss_slippage(
    order_size: float,
    daily_vol: float,
    daily_volume: float,
    risk_aversion: float = 1.0,
) -> float:
    """Simplified Almgren-Chriss market impact.

    Permanent impact: gamma * |order_size|
    Temporary impact: eta * |order_size| / (T * daily_volume)

    Args:
        order_size: Size of the order (units).
        daily_vol: Daily volatility (decimal).
        daily_volume: Daily traded volume (units).
        risk_aversion: Risk aversion parameter.

    Returns:
        Total slippage cost.
    """
    if daily_volume <= 0:
        return 0.0
    gamma = 0.1 * daily_vol / daily_volume  # permanent impact coefficient
    eta = 0.05 * daily_vol  # temporary impact coefficient

    permanent = gamma * abs(order_size)
    temporary = eta * abs(order_size) / daily_volume
    risk_term = risk_aversion * daily_vol * np.sqrt(abs(order_size) / daily_volume)

    return permanent + temporary + risk_term


def simulate_execution(
    prices: pd.Series,
    signals: pd.Series,
    execution_model: str = "almgren_chriss",
    cost_profile: dict = None,
) -> pd.DataFrame:
    """Apply execution model to trading signals.

    Args:
        prices: Asset price series.
        signals: Trading signals {+1, -1, 0} at each time point.
        execution_model: 'const', 'sqrt', or 'almgren_chriss'.
        cost_profile: Dict with keys: fee_bps, slippage_bps, daily_vol, daily_volume.

    Returns:
        DataFrame with columns: signal, trade_size, price, slippage_cost, net_price.
    """
    if cost_profile is None:
        cost_profile = {}
    common = prices.index.intersection(signals.index)
    prices = prices.loc[common]
    signals = signals.loc[common]

    daily_vol = cost_profile.get("daily_vol", prices.pct_change().std())
    daily_volume = cost_profile.get("daily_volume", 100000)
    slippage_bps = cost_profile.get("slippage_bps", 1.0)

    trades = pd.DataFrame({
        "signal": signals,
        "price": prices,
    }, index=common)
    trades["trade_size"] = trades["signal"].diff().fillna(0)

    slippage = np.zeros(len(trades))
    for i in range(len(trades)):
        size = trades["trade_size"].iloc[i]
        if size == 0:
            continue
        if execution_model == "const":
            slippage[i] = const_slippage(size, slippage_bps)
        elif execution_model == "sqrt":
            slippage[i] = sqrt_slippage(size, daily_vol, daily_volume)
        else:
            slippage[i] = almgren_chriss_slippage(size, daily_vol, daily_volume)

    trades["slippage_cost"] = slippage
    trades["net_price"] = trades["price"] - np.sign(trades["trade_size"]) * trades["slippage_cost"]
    return trades
