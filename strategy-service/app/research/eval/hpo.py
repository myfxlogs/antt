"""Hyperparameter optimization (HPO) with trial counting."""

import numpy as np
from itertools import product


def run_hpo_trial(
    train_fn: callable,
    param_grid: dict,
    n_trials: int = 8,
    seed: int = 42,
) -> dict:
    """Simple grid/random search over a hyperparameter grid.

    Args:
        train_fn: Function that takes params dict, returns metric float.
        param_grid: Dict of param_name -> list of values.
        n_trials: Maximum number of combinations to try.
        seed: Random seed.

    Returns:
        Dict with keys: best_params, best_score, all_scores, n_trials.
    """
    rng = np.random.RandomState(seed)
    keys = list(param_grid.keys())
    values = [param_grid[k] for k in keys]

    # Generate all combinations
    all_combos = list(product(*values))
    if len(all_combos) > n_trials:
        idxs = rng.choice(len(all_combos), n_trials, replace=False)
        combos = [all_combos[i] for i in idxs]
    else:
        combos = all_combos

    best_score = -np.inf
    best_params = None
    all_scores = []

    for combo in combos:
        params = dict(zip(keys, combo))
        try:
            score = train_fn(params)
            all_scores.append({"params": params, "score": float(score)})
            if score > best_score:
                best_score = score
                best_params = params
        except Exception:
            all_scores.append({"params": params, "score": None})

    return {
        "best_params": best_params,
        "best_score": round(float(best_score), 4) if best_score > -np.inf else 0.0,
        "all_scores": all_scores,
        "n_trials": len(combos),
    }
