-- Persist auto-detected market regime snapshot per strategy experiment (QuantDinger-style single narrative).
ALTER TABLE strategy_experiments
    ADD COLUMN IF NOT EXISTS detected_regime_snapshot TEXT;
