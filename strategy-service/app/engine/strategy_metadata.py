"""Parse StrategyMetadata from leading comment tags (母方案 §8.3).

Supported tags (line comments, case-insensitive tag name):
  # @strategyType SignalStrategy
  # @name ...
  # @description ...
  # @param <key> <type> <default> <description...>
  # @risk <key> <value>
  # @requiredColumns col1,col2
  # @supportedTimeframes M1,M5,H1

Unknown tags are ignored. Malformed @param lines produce warnings, not hard errors.
"""

from __future__ import annotations

import re
from dataclasses import dataclass, field, asdict
from typing import Any, Dict, List, Optional, Tuple


_TAG = re.compile(
    r"^\s*#\s*@(?P<tag>[a-zA-Z0-9_]+)\s+(?P<rest>.*?)\s*$",
)


@dataclass
class StrategyMetadata:
    strategy_type: str = ""
    name: str = ""
    description: str = ""
    parameters: List[Dict[str, Any]] = field(default_factory=list)
    risk_defaults: Dict[str, str] = field(default_factory=dict)
    required_columns: List[str] = field(default_factory=list)
    supported_timeframes: List[str] = field(default_factory=list)
    warnings: List[str] = field(default_factory=list)

    def to_dict(self) -> Dict[str, Any]:
        return asdict(self)


def _split_csv(s: str) -> List[str]:
    parts = [p.strip() for p in s.split(",")]
    return [p for p in parts if p]


def _parse_param_line(rest: str, warnings: List[str]) -> Optional[Dict[str, Any]]:
    # key type default ...description
    tokens = rest.split()
    if len(tokens) < 3:
        warnings.append(f"@param 格式不完整: {rest!r}")
        return None
    key, value_type, default_token = tokens[0], tokens[1], tokens[2]
    desc = " ".join(tokens[3:]) if len(tokens) > 3 else ""
    return {
        "key": key,
        "type": value_type.lower(),
        "default": default_token,
        "description": desc,
    }


def parse_strategy_metadata(source: str, max_lines: int = 200) -> StrategyMetadata:
    meta = StrategyMetadata()
    if not source or not source.strip():
        meta.warnings.append("代码为空")
        return meta

    lines = source.splitlines()[:max_lines]
    for raw in lines:
        m = _TAG.match(raw)
        if not m:
            continue
        tag = m.group("tag").lower()
        rest = m.group("rest").strip()
        if tag == "strategytype":
            meta.strategy_type = rest
        elif tag == "name":
            meta.name = rest
        elif tag == "description":
            meta.description = rest
        elif tag == "param":
            p = _parse_param_line(rest, meta.warnings)
            if p:
                meta.parameters.append(p)
        elif tag == "risk":
            parts = rest.split()
            if len(parts) >= 2:
                meta.risk_defaults[parts[0]] = parts[1]
            else:
                meta.warnings.append(f"@risk 格式不完整: {rest!r}")
        elif tag == "requiredcolumns":
            meta.required_columns = _split_csv(rest)
        elif tag == "supportedtimeframes":
            meta.supported_timeframes = [x.upper() for x in _split_csv(rest)]

    if not meta.strategy_type.strip():
        meta.warnings.append("缺少 @strategyType；建议显式声明 SignalStrategy 等类型")

    return meta


def merge_validate_warnings(valid: bool, py_warnings: List[str], meta: StrategyMetadata) -> Tuple[StrategyMetadata, List[str]]:
    out = list(py_warnings or [])
    out.extend(meta.warnings)
    return meta, out
