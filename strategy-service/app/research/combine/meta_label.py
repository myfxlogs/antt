"""Meta-Labeling: secondary model for position sizing on top of primary signals."""

import numpy as np
import pandas as pd
from sklearn.linear_model import LogisticRegression


def train_meta_label_model(
    features: pd.DataFrame,
    primary_signal: pd.Series,
    labels: pd.Series,
    embargo: int = 5,
) -> LogisticRegression:
    """Train a meta-labeling model (binary classifier).

    The model learns to predict whether a trade taken on the primary
    signal direction will be profitable, enabling dynamic position sizing.

    Args:
        features: Feature DataFrame (market regime, volatility, spread, etc.).
        primary_signal: Primary signal series {+1, -1, 0}.
        labels: Triple-barrier or fixed-horizon labels {+1, -1, 0}.
        embargo: Embargo period (bars).

    Returns:
        Trained LogisticRegression model.
    """
    # Align all series
    common = features.index.intersection(primary_signal.index).intersection(labels.index)
    if len(common) < 100:
        return LogisticRegression()

    X = features.loc[common]
    sig = primary_signal.loc[common]
    lab = labels.loc[common]

    # Only consider entries where primary signal is non-zero
    entry_mask = sig != 0
    if entry_mask.sum() < 50:
        return LogisticRegression()

    X_entry = X[entry_mask]
    sig_entry = sig[entry_mask]
    lab_entry = lab[entry_mask]

    # Meta-label: +1 if signal direction matches label direction, 0 otherwise
    y = ((sig_entry > 0) & (lab_entry > 0)) | ((sig_entry < 0) & (lab_entry < 0))
    y = y.astype(int)

    if y.nunique() < 2:
        return LogisticRegression()

    model = LogisticRegression(
        C=1.0,
        class_weight="balanced",
        max_iter=1000,
        random_state=42,
    )
    model.fit(X_entry, y)
    return model


def predict_meta_label(
    model: LogisticRegression,
    features: pd.DataFrame,
    primary_signal: pd.Series,
) -> pd.Series:
    """Generate meta-label probabilities (confidence scores).

    Args:
        model: Trained LogisticRegression model.
        features: Feature DataFrame aligned with prediction times.
        primary_signal: Primary signal series.

    Returns:
        Series of meta-label probabilities [0, 1], where 1 means
        high confidence in the trade direction.
    """
    if not hasattr(model, "predict_proba"):
        return pd.Series(0.5, index=features.index)

    common = features.index.intersection(primary_signal.index)
    X = features.loc[common]
    sig = primary_signal.loc[common]

    proba = model.predict_proba(X)
    # proba[:, 1] is probability of class 1 (profitable trade)
    confidence = pd.Series(proba[:, 1], index=X.index)

    # Only provide confidence where primary signal is non-zero
    confidence[sig == 0] = 0.0
    return confidence


def apply_meta_sizing(
    primary_signal: pd.Series,
    confidence: pd.Series,
    base_size: float = 1.0,
    min_confidence: float = 0.5,
) -> pd.Series:
    """Apply meta-label confidence to position sizing.

    Args:
        primary_signal: Directional signal {+1, -1, 0}.
        confidence: Meta-label confidence [0, 1].
        base_size: Maximum position size.
        min_confidence: Minimum confidence threshold to take any position.

    Returns:
        Scaled position sizes (direction × size).
    """
    common = primary_signal.index.intersection(confidence.index)
    sig = primary_signal.loc[common].fillna(0)
    conf = confidence.loc[common].fillna(0)

    # Zero out low-confidence entries
    sig = sig.where(conf >= min_confidence, 0)

    # Scale by confidence (Kelly-like fraction)
    sizes = sig * base_size * conf
    return sizes.clip(-base_size, base_size)
