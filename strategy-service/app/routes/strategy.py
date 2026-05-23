import asyncio
import os
import time

import numpy as np
from fastapi import APIRouter

from app.engine.params_extractor import extract_required_params
from app.engine.sandbox import StrategyRunner, StrategyRuntimeError, validate_strategy_code
from app.engine.strategy_metadata import parse_strategy_metadata
from app.schemas import (
    StrategyExecuteRequest,
    StrategyExecuteResponse,
    StrategyExtractMetadataRequest,
    StrategyExtractMetadataResponse,
    StrategyMetadataPayload,
    StrategyValidateRequest,
    StrategyValidateResponse,
    TradeSignal,
)

router = APIRouter()

# ── 允许的信号类型 ──
_ALLOWED_SIGNALS = frozenset({
    'buy', 'sell', 'hold', 'close',
    'buy_limit', 'sell_limit', 'buy_stop', 'sell_stop',
    'buy_stop_limit', 'sell_stop_limit', 'cancel_pending',
})

# ── 上下文默认嵌套键 ──
_CONTEXT_SAFE_DEFAULTS = (
    ('position', {}),
    ('params', {}),
    ('runtime', {}),
    ('risk', {}),
    ('indicators', {}),
)


def _build_execution_context(request: StrategyExecuteRequest) -> dict:
    """从请求构建沙箱执行上下文（包含 numpy 数组和元数据）。"""
    klines = request.market_data.klines
    close_prices = np.array([k.close_price for k in klines])
    bar_times_ms = [int(k.close_time.timestamp() * 1000) for k in klines]
    current_price = request.market_data.current_price
    if current_price is None and len(close_prices) > 0:
        current_price = float(close_prices[-1])
    ctx = {
        'close': close_prices,
        'open': np.array([k.open_price for k in klines], dtype=float),
        'high': np.array([k.high_price for k in klines], dtype=float),
        'low': np.array([k.low_price for k in klines], dtype=float),
        'volume': np.array([k.volume for k in klines], dtype=float),
        'bar_times_ms': bar_times_ms,
        'bar_time_ms': bar_times_ms[-1] if bar_times_ms else None,
        'symbol': request.market_data.symbol,
        'timeframe': request.market_data.timeframe,
        'current_price': current_price or 0,
    }
    if request.context:
        ctx.update(request.context)
    # 确保嵌套键存在（沙箱内代码依赖这些键不为 None）
    for key, default in _CONTEXT_SAFE_DEFAULTS:
        if key not in ctx or ctx[key] is None:
            ctx[key] = default
    return ctx


def _build_signal_response(signal_data: dict, symbol: str) -> TradeSignal:
    """从沙箱输出构建 TradeSignal 模型。"""
    return TradeSignal(
        signal=str(signal_data.get('signal', 'hold')).strip().lower(),
        symbol=signal_data.get('symbol', symbol),
        price=signal_data.get('price'),
        volume=signal_data.get('volume'),
        stop_loss=signal_data.get('stop_loss'),
        take_profit=signal_data.get('take_profit'),
        confidence=float(signal_data.get('confidence', 0.5)),
        reason=signal_data.get('reason'),
        risk_level=signal_data.get('risk_level', 'medium'),
    )


def _build_error_response(error: str, start_time: float) -> StrategyExecuteResponse:
    """构建统一的错误响应。"""
    elapsed = (time.time() - start_time) * 1000
    return StrategyExecuteResponse(success=False, error=error, execution_time_ms=elapsed, logs=[])


@router.post("/api/strategy/validate", response_model=StrategyValidateResponse)
async def validate_strategy(request: StrategyValidateRequest):
    try:
        result = validate_strategy_code(request.strategy_code)
        params = extract_required_params(request.strategy_code) if result.valid else []
        return StrategyValidateResponse(
            valid=result.valid,
            errors=list(result.errors),
            warnings=list(result.warnings),
            parameters=params,
        )
    except Exception as e:
        return StrategyValidateResponse(valid=False, errors=[f"验证错误: {e}"], warnings=[], parameters=[])


@router.post("/api/strategy/extract-metadata", response_model=StrategyExtractMetadataResponse)
async def extract_strategy_metadata(request: StrategyExtractMetadataRequest):
    meta = parse_strategy_metadata(request.strategy_code or "")
    payload = StrategyMetadataPayload(
        strategy_type=meta.strategy_type,
        name=meta.name,
        description=meta.description,
        parameters=list(meta.parameters),
        risk_defaults=dict(meta.risk_defaults),
        required_columns=list(meta.required_columns),
        supported_timeframes=list(meta.supported_timeframes),
        warnings=list(meta.warnings),
    )
    return StrategyExtractMetadataResponse(metadata=payload)


@router.post("/api/strategy/execute", response_model=StrategyExecuteResponse)
async def execute_strategy(request: StrategyExecuteRequest):
    """执行策略：构建上下文 → 沙箱运行 → 验证信号 → 返回结果。"""
    start_time = time.time()
    try:
        context = _build_execution_context(request)
        timeout_ms = int(os.getenv('BACKTEST_TIMEOUT', '120')) * 1000
        runner = StrategyRunner(request.strategy_code, timeout_ms=timeout_ms)
        loop = asyncio.get_event_loop()
        signal_data = await loop.run_in_executor(None, runner.call, context)

        elapsed = (time.time() - start_time) * 1000
        if not isinstance(signal_data, dict):
            return _build_error_response("策略未返回有效信号", start_time)

        action = str(signal_data.get('signal', 'hold')).strip().lower()
        if action not in _ALLOWED_SIGNALS:
            return _build_error_response("signal 字段不支持，允许: buy/sell/hold/close 与挂单类型", start_time)

        signal = _build_signal_response(signal_data, request.market_data.symbol)
        runtime = context.get('runtime') if isinstance(context.get('runtime'), dict) else None
        return StrategyExecuteResponse(
            success=True, signal=signal, runtime=runtime,
            execution_time_ms=elapsed, logs=[],
        )
    except StrategyRuntimeError as e:
        return _build_error_response(str(e), start_time)
    except Exception as e:
        return _build_error_response(f"服务器错误: {e}", start_time)
