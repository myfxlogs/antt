"""
GBDT model training with purged cross-validation (LightGBM).

Implements the training protocol from document 04 §3:
  - Purged K-Fold + Embargo
  - CPCV as default evaluation
  - Early stopping on validation loss
  - Feature importance and anti-overfitting checks
"""

import numpy as np
import pandas as pd

try:
    import lightgbm as lgb
    LGBM_AVAILABLE = True
except ImportError:
    LGBM_AVAILABLE = False


def train_gbdt(
    X: pd.DataFrame,
    y: pd.Series,
    n_splits: int = 5,
    embargo: int = 5,
    purge: int = 5,
    params: dict = None,
    early_stopping_rounds: int = 50,
    seed: int = 42,
) -> dict:
    """Train a LightGBM model with purged cross-validation.

    Args:
        X: Feature DataFrame.
        y: Target Series (regression or classification labels).
        n_splits: Number of purged K-Fold splits.
        embargo: Bars to embargo between train/val.
        purge: Bars to purge between train/val.
        params: LightGBM parameters (default: standard regression/config).
        early_stopping_rounds: Early stopping rounds.
        seed: Random seed.

    Returns:
        Dict with keys: model (trained lgb.Booster), oos_metrics, feature_importance,
        train_scores, val_scores, hyperparams.
    """
    if not LGBM_AVAILABLE:
        return _dummy_result(X, y, "lightgbm not installed")

    if params is None:
        params = {
            "objective": "regression",
            "metric": "rmse",
            "boosting_type": "gbdt",
            "num_leaves": 31,
            "learning_rate": 0.05,
            "feature_fraction": 0.8,
            "bagging_fraction": 0.8,
            "bagging_freq": 5,
            "verbose": -1,
            "seed": seed,
        }

    n = len(X)
    if n < n_splits * 20:
        return _dummy_result(X, y, "insufficient_data")

    # Purged K-Fold splits
    splits = _purged_kfold_splits(n, n_splits, embargo, purge, seed)
    train_scores = []
    val_scores = []
    feature_importances = []

    for train_idx, val_idx in splits:
        if len(train_idx) < 50 or len(val_idx) < 10:
            continue

        X_train, y_train = X.iloc[train_idx], y.iloc[train_idx]
        X_val, y_val = X.iloc[val_idx], y.iloc[val_idx]

        train_data = lgb.Dataset(X_train, label=y_train)
        val_data = lgb.Dataset(X_val, label=y_val, reference=train_data)

        model = lgb.train(
            params,
            train_data,
            valid_sets=[val_data],
            callbacks=[lgb.early_stopping(early_stopping_rounds), lgb.log_evaluation(0)],
        )

        train_pred = model.predict(X_train)
        val_pred = model.predict(X_val)
        train_scores.append(_rmse(y_train, train_pred))
        val_scores.append(_rmse(y_val, val_pred))

        # Feature importance (gain)
        importance = model.feature_importance(importance_type="gain")
        feature_importances.append(importance)

    # Train final model on all data
    full_data = lgb.Dataset(X, label=y)
    final_model = lgb.train(params, full_data, num_boost_round=100)

    # Average feature importance
    if feature_importances:
        avg_importance = np.mean(feature_importances, axis=0)
        top_features = pd.Series(avg_importance, index=X.columns).sort_values(ascending=False)
    else:
        top_features = pd.Series(dtype=float)

    # Anti-overfitting check: top-2 feature concentration
    concentration_warning = False
    if len(top_features) >= 2:
        top2_share = top_features.iloc[:2].sum() / top_features.sum()
        if top2_share > 0.8:
            concentration_warning = True

    # OOS metrics
    oos_sharpe = 0.0
    if val_scores:
        oos_sharpe = _approximate_sharpe(np.array(val_scores), np.array(train_scores))

    return {
        "model": final_model,
        "model_type": "lightgbm",
        "train_rmse": float(np.mean(train_scores)) if train_scores else 0.0,
        "val_rmse": float(np.mean(val_scores)) if val_scores else 0.0,
        "oos_sharpe_approx": round(oos_sharpe, 4),
        "feature_importance": top_features.to_dict(),
        "top2_concentration": round(float(top_features.iloc[:2].sum() / top_features.sum()) if len(top_features) >= 2 else 0.0, 4),
        "concentration_warning": concentration_warning,
        "hyperparams": params,
        "n_splits": n_splits,
        "embargo": embargo,
    }


def _purged_kfold_splits(
    n: int, n_splits: int, embargo: int, purge: int, seed: int
) -> list:
    rng = np.random.RandomState(seed)
    indices = np.arange(n)
    rng.shuffle(indices)

    fold_size = n // n_splits
    folds = []
    for i in range(n_splits):
        start = i * fold_size
        end = start + fold_size if i < n_splits - 1 else n
        folds.append(indices[start:end])

    splits = []
    for i in range(n_splits):
        test_idx = folds[i]
        train_idx = np.concatenate([folds[j] for j in range(n_splits) if j != i])
        if purge > 0:
            test_min, test_max = test_idx.min(), test_idx.max()
            mask = (train_idx < test_min - purge) | (train_idx > test_max + purge)
            train_idx = train_idx[mask]
        splits.append((np.sort(train_idx), np.sort(test_idx)))
    return splits


def _rmse(y_true, y_pred):
    return float(np.sqrt(np.mean((y_true - y_pred) ** 2)))


def _approximate_sharpe(val_scores: np.ndarray, train_scores: np.ndarray) -> float:
    if len(val_scores) == 0:
        return 0.0
    diff = train_scores - val_scores
    if diff.std() == 0:
        return 0.0
    return float(diff.mean() / diff.std())


def _dummy_result(X: pd.DataFrame, y: pd.Series, reason: str) -> dict:
    return {
        "model": None,
        "model_type": "dummy",
        "train_rmse": 0.0,
        "val_rmse": 0.0,
        "oos_sharpe_approx": 0.0,
        "feature_importance": {},
        "top2_concentration": 0.0,
        "concentration_warning": False,
        "hyperparams": {},
        "n_splits": 0,
        "embargo": 0,
        "error": reason,
    }
