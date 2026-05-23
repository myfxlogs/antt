"""Research task runner — factor tests, model training, and robustness."""

import numpy as np
import pandas as pd

from ..data.loader import DataLoader
from ..data.clean import clean_ohlcv
from ..data.features import derive_features
from ..factors.base import compute_factor
from ..eval.single_factor import run_single_factor_test
from ..eval.robustness import run_robustness_suite
from ..combine.ml_gbdt import train_gbdt


class TaskRunner:
    """Orchestrates quantitative research tasks via ``ctx`` dict."""

    def run_factor_test(self, ctx: dict) -> dict:
        """Load dataset, compute factor, run single-factor evaluation."""
        dataset_id = ctx.get("dataset_id", "")
        factor_id = ctx.get("factor_id", "")
        horizon = int(ctx.get("horizon", 1))
        n_groups = int(ctx.get("n_groups", 5))

        if not dataset_id or not factor_id:
            return {"factor_id": factor_id, "verdict": "failed",
                    "verdict_reasons": ["missing dataset_id or factor_id"]}

        try:
            raw = DataLoader().load_bars(dataset_id)
        except (NotImplementedError, KeyError) as e:
            return {"factor_id": factor_id, "verdict": "failed",
                    "verdict_reasons": [f"data_load_error: {e}"]}

        if raw.empty:
            return {"factor_id": factor_id, "verdict": "failed",
                    "verdict_reasons": ["empty_dataset"]}

        df = clean_ohlcv(raw)
        factor = compute_factor(factor_id, df)
        factor.name = factor_id

        fwd_ret = df["close"].shift(-horizon) / df["close"] - 1.0
        return run_single_factor_test(factor, pd.DataFrame({str(horizon): fwd_ret}),
                                      n_groups=n_groups)

    def run_model_train(self, ctx: dict) -> dict:
        """Load features, train GBDT, return metrics."""
        dataset_id = ctx.get("dataset_id", "")
        horizon = int(ctx.get("horizon", 5))
        n_splits = int(ctx.get("n_splits", 5))

        if not dataset_id:
            return {"model_type": "dummy", "error": "missing dataset_id"}

        try:
            raw = DataLoader().load_bars(dataset_id)
        except (NotImplementedError, KeyError) as e:
            return {"model_type": "dummy", "error": str(e)}

        if raw.empty:
            return {"model_type": "dummy", "error": "empty_dataset"}

        df = clean_ohlcv(raw)
        features = derive_features(df)
        y = features["close"].shift(-horizon) / features["close"] - 1.0
        y = y.dropna()

        drop_cols = {"open", "high", "low", "close", "volume", "timestamp"}
        X = features.drop(columns=[c for c in drop_cols if c in features.columns],
                          errors="ignore")
        X = X.replace([np.inf, -np.inf], np.nan).ffill().fillna(0)

        common = X.index.intersection(y.index)
        return train_gbdt(X.loc[common], y.loc[common], n_splits=n_splits)

    def run_robustness(self, ctx: dict) -> dict:
        """Run full 13-dimension robustness suite."""
        dataset_id = ctx.get("dataset_id", "")
        hypothesis_id = ctx.get("hypothesis_id", "unknown")
        returns = ctx.get("returns")
        benchmark = ctx.get("benchmark_returns")

        if returns is None:
            try:
                raw = DataLoader().load_bars(dataset_id)
                returns = clean_ohlcv(raw)["close"].pct_change().dropna()
            except (NotImplementedError, KeyError):
                returns = pd.Series(dtype=float)

        if benchmark is None:
            benchmark = pd.Series(0.0, index=returns.index)

        return run_robustness_suite(
            returns=returns,
            benchmark_returns=benchmark,
            subject={"kind": "hypothesis", "id": hypothesis_id},
            hypothesis_id=hypothesis_id,
            dataset_id=dataset_id,
            n_trials=int(ctx.get("n_trials", 1)),
        )
