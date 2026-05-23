"""Data loader module - fetches OHLCV data via ConnectRPC from the backend."""

from typing import Optional

import pandas as pd


def fetch_bars_via_connectrpc(dataset_id: str) -> list[dict]:
    """Stub for ConnectRPC bar fetch.

    Replace this function with a real gRPC/ConnectRPC call to the backend
    kline service.  The contract is:

        request  -> {dataset_id: str}
        response -> [{timestamp, open, high, low, close, volume}, ...]

    Args:
        dataset_id: Unique identifier for the dataset / symbol pair.

    Returns:
        List of OHLCV dicts, each keyed by timestamp, open, high, low,
        close, volume.

    Raises:
        NotImplementedError: Always, until the real transport is wired in.
    """
    raise NotImplementedError(
        "fetch_bars_via_connectrpc is a stub. "
        "Wire the real ConnectRPC client to the backend kline service."
    )


class DataLoader:
    """Fetches OHLCV kline bars for a dataset and returns a pandas DataFrame.

    The loader is intentionally thin: it translates raw dicts from the
    transport layer into a typed DataFrame.  All cleaning and feature
    engineering happens downstream in ``data/clean.py`` and
    ``data/features.py``.
    """

    def load_bars(self, dataset_id: str) -> pd.DataFrame:
        """Fetch kline bars for *dataset_id* and return a DataFrame.

        Columns: timestamp, open, high, low, close, volume.
        The ``timestamp`` column is parsed as a pandas DatetimeIndex.

        Args:
            dataset_id: Backend dataset / symbol identifier.

        Returns:
            pd.DataFrame with columns
            [timestamp, open, high, low, close, volume].

        Raises:
            NotImplementedError: Propagated from the transport stub.
        """
        raw: list[dict] = fetch_bars_via_connectrpc(dataset_id)
        df = pd.DataFrame(raw)

        # Normalise column names to lowercase.
        df.columns = [c.lower() for c in df.columns]

        required = {"timestamp", "open", "high", "low", "close", "volume"}
        missing = required - set(df.columns)
        if missing:
            raise KeyError(
                f"DataLoader: response missing columns {sorted(missing)}"
            )

        # Ensure timestamp is datetime and set as index.
        df["timestamp"] = pd.to_datetime(df["timestamp"], utc=True)
        df = df.set_index("timestamp").sort_index()
        df = df[["open", "high", "low", "close", "volume"]].astype(float)

        return df
