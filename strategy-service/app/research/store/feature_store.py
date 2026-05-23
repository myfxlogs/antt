"""Feature Store — materialize computed features to Parquet files."""

import os
from pathlib import Path
from typing import Optional

import pandas as pd

DEFAULT_STORE_DIR = Path(os.environ.get("FEATURE_STORE_DIR", "/tmp/feature_store"))


class FeatureStore:
    """Materialize and retrieve features via Parquet files.

    Partitioned by symbol/timeframe/date (Hive-style).
    """

    def __init__(self, base_dir: str = None):
        self.base_dir = Path(base_dir) if base_dir else DEFAULT_STORE_DIR
        self.base_dir.mkdir(parents=True, exist_ok=True)

    def save(
        self,
        df: pd.DataFrame,
        name: str,
        partition_cols: Optional[list] = None,
    ) -> str:
        """Save DataFrame to Parquet with optional Hive partitioning.

        Args:
            df: DataFrame to save.
            name: Logical feature name.
            partition_cols: Columns to partition by (e.g., ['symbol', 'date']).

        Returns:
            Path string where data was written.
        """
        path = self.base_dir / name
        if partition_cols:
            try:
                import pyarrow.parquet as pq
                table = pq.Table.from_pandas(df)
                pq.write_to_dataset(
                    table,
                    root_path=str(path),
                    partition_cols=partition_cols,
                    existing_data_behavior="overwrite_or_ignore",
                )
            except ImportError:
                df.to_parquet(path / "data.parquet", index=False)
        else:
            path.mkdir(parents=True, exist_ok=True)
            df.to_parquet(path / "data.parquet", index=False)
        return str(path)

    def load(
        self,
        name: str,
        filters: Optional[list] = None,
    ) -> pd.DataFrame:
        """Load features from Parquet.

        Args:
            name: Logical feature name.
            filters: Parquet filter expressions (e.g., [('symbol', '=', 'EURUSD')]).

        Returns:
            DataFrame with loaded features.
        """
        path = self.base_dir / name
        if not path.exists():
            return pd.DataFrame()

        if filters:
            try:
                import pyarrow.parquet as pq
                table = pq.read_table(str(path), filters=filters)
                return table.to_pandas()
            except ImportError:
                pass

        parquet_files = list(path.rglob("*.parquet"))
        if not parquet_files:
            return pd.DataFrame()
        dfs = [pd.read_parquet(f) for f in parquet_files]
        combined = pd.concat(dfs, ignore_index=True)
        if filters:
            for col, op, val in filters:
                if op == "=" and col in combined.columns:
                    combined = combined[combined[col] == val]
        return combined
