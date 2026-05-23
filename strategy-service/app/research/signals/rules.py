"""Built-in signal definitions — registered at import time."""

from .registry import SignalSpec, register_signal

# Signal 1: Momentum breakout — trades when mom_20 exceeds breakout thresholds
sig_mom_breakout = SignalSpec(
    signal_id="sig_mom_breakout",
    base_factor_id="mom_20",
    rule="breakout",
    params_default={"upper": 1.5, "lower": -1.5},
    regime="trend",
    horizon="5D",
)
register_signal(sig_mom_breakout)

# Signal 2: RSI threshold — trades when RSI deviation crosses z-score threshold
sig_rsi_threshold = SignalSpec(
    signal_id="sig_rsi_threshold",
    base_factor_id="rsi_dev_14",
    rule="threshold_zscore",
    params_default={"threshold": 1.0},
    regime="range",
    horizon="3D",
)
register_signal(sig_rsi_threshold)

# Signal 3: Volatility regime — trades based on vol_20 driven regime shifts
sig_vol_regime = SignalSpec(
    signal_id="sig_vol_regime",
    base_factor_id="vol_20",
    rule="threshold_zscore",
    params_default={"threshold": 1.0},
    regime="any",
    horizon="5D",
)
register_signal(sig_vol_regime)
