"""L2 feature derivation from cleaned OHLCV data."""

import numpy as np
import pandas as pd
from scipy.special import binom


def compute_rsi(close: pd.Series, period: int = 14) -> pd.Series:
    """Compute Relative Strength Index.

    Args:
        close: Price series.
        period: Lookback period.

    Returns:
        RSI series (0-100).
    """
    delta = close.diff()
    gain = delta.clip(lower=0)
    loss = (-delta).clip(lower=0)
    avg_gain = gain.rolling(period).mean()
    avg_loss = loss.rolling(period).mean()
    rs = avg_gain / avg_loss.replace(0, np.nan)
    return 100.0 - (100.0 / (1.0 + rs))


def compute_macd(
    close: pd.Series, fast: int = 12, slow: int = 26, signal: int = 9
) -> pd.DataFrame:
    """Compute MACD indicator.

    Args:
        close: Price series.
        fast: Fast EMA period.
        slow: Slow EMA period.
        signal: Signal line EMA period.

    Returns:
        DataFrame with columns [macd, signal, histogram].
    """
    ema_fast = close.ewm(span=fast, adjust=False).mean()
    ema_slow = close.ewm(span=slow, adjust=False).mean()
    macd_line = ema_fast - ema_slow
    signal_line = macd_line.ewm(span=signal, adjust=False).mean()
    histogram = macd_line - signal_line
    return pd.DataFrame(
        {"macd": macd_line, "signal": signal_line, "histogram": histogram},
        index=close.index,
    )


def frac_diff(
    series: pd.Series, d: float, threshold: float = 1e-5
) -> pd.Series:
    """Fractional differentiation for stationarity preservation.

    Uses fixed-width window expansion with binomial weights.  Follows the
    López de Prado fractionally-differentiated features method.

    Args:
        series: Input time series (e.g. log prices).
        d: Fractional differencing order (0 < d < 1 recommended).
        threshold: Minimum absolute weight to include in the window.

    Returns:
        Fractionally-differentiated series.
    """
    if d <= 0 or d >= 1:
        raise ValueError(f"d must be in (0, 1), got {d}")

    series = series.dropna()
    n = len(series)
    # Compute weights until they fall below threshold
    weights_abs = [1.0]
    k = 1
    while True:
        w = (-1) ** k * binom(d, k)
        if abs(w) < threshold:
            break
        weights_abs.append(w)
        k += 1
    # Apply fractional difference
    w_len = len(weights_abs)
    weights = np.array(weights_abs)
    result = np.full(n, np.nan)
    for i in range(w_len - 1, n):
        result[i] = np.dot(weights, series.iloc[i - w_len + 1 : i + 1].values[::-1])
    return pd.Series(result, index=series.index)


def derive_features(df: pd.DataFrame) -> pd.DataFrame:
    """Derive L2 features from cleaned OHLCV DataFrame.

    Args:
        df: DataFrame indexed by timestamp with columns
            [open, high, low, close, volume].

    Returns:
        DataFrame with derived features appended.
    """
    if df.empty:
        return df

    out = df.copy()
    close = out["close"]
    high = out["high"]
    low = out["low"]

    # Log return
    out["log_return"] = np.log(close / close.shift(1))

    # True range
    prev_close = close.shift(1)
    out["true_range"] = np.maximum(
        high - low,
        np.maximum(
            (high - prev_close).abs(),
            (low - prev_close).abs(),
        ),
    )

    # VWAP approximation
    out["vwap"] = (high + low + close) / 3.0

    # Rolling high/low
    out["hhv_20"] = close.rolling(20).max()
    out["llv_20"] = close.rolling(20).min()

    # Moving average
    out["ma_20"] = close.rolling(20).mean()

    # ATR-14
    out["atr_14"] = out["true_range"].rolling(14).mean()

    # RSI-14
    out["rsi_14"] = compute_rsi(close, 14)

    # MACD
    macd_df = compute_macd(close)
    out["macd"] = macd_df["macd"]
    out["macd_signal"] = macd_df["signal"]
    out["macd_hist"] = macd_df["histogram"]

    return out
