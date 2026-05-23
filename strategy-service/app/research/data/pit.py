"""Point-in-Time correctness verification and data-leakage checks."""

import numpy as np
import pandas as pd


def pit_check(
    df: pd.DataFrame, feature_cols: list, label_cols: list
) -> bool:
    """Verify no future information leaks into feature columns.

    For each row t, feature values should only depend on data at or before
    time t.  This is a simplified static check that looks for common
    look-ahead patterns (e.g. shift(-1) in features).

    Args:
        df: DataFrame indexed by timestamp.
        feature_cols: Names of columns designated as features.
        label_cols: Names of columns designated as labels.

    Returns:
        True if clean; False if a potential leak is detected.
    """
    if df.empty:
        return True
    # Check that no feature column uses shift(-k) patterns
    # by computing lead correlations: if feature[t] strongly correlates
    # with label[t], there might be leakage through label columns bleeding
    # into features via construction.
    # This is a simplified heuristic.
    for fcol in feature_cols:
        if fcol not in df.columns:
            continue
        for lcol in label_cols:
            if lcol not in df.columns:
                continue
            series_f = df[fcol].dropna()
            series_l = df[lcol].dropna()
            common = series_f.index.intersection(series_l.index)
            if len(common) < 30:
                continue
            # Check if feature[t] predicts label[t] too well
            # (potential same-bar leakage from label construction)
            corr = series_f.loc[common].corr(series_l.loc[common])
            if abs(corr) > 0.95:
                return False
    return True


def assert_no_overlap(
    train_indices: np.ndarray,
    val_indices: np.ndarray,
    label_horizon: int,
) -> None:
    """Assert no temporal overlap between train and validation windows.

    Accounts for the embargo period imposed by *label_horizon*: no
    validation sample may fall within *label_horizon* bars after any
    training sample.

    Args:
        train_indices: 1-D integer array of training bar indices.
        val_indices: 1-D integer array of validation bar indices.
        label_horizon: Minimum gap (in bars) between a training sample
                       and the nearest validation sample.

    Raises:
        ValueError: If overlap is detected.
    """
    if len(train_indices) == 0 or len(val_indices) == 0:
        return
    train_max = np.max(train_indices)
    val_min = np.min(val_indices)
    if val_min <= train_max + label_horizon:
        raise ValueError(
            f"Data leakage: validation starts at bar {val_min} "
            f"but training ends at bar {train_max} with "
            f"label_horizon={label_horizon}. "
            f"Need at least {train_max + label_horizon - val_min + 1} "
            f"bars of embargo."
        )
