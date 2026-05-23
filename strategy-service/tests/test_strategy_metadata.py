from app.engine.strategy_metadata import parse_strategy_metadata


def test_parse_full_header():
    src = '''# @strategyType SignalStrategy
# @name MA Crossover Basic
# @description Moving average crossover example for EURUSD.
# @param fast_len int 20 Fast MA length
# @param slow_len int 60 Slow MA length
# @risk maxRiskPct 0.01
# @risk stopLossPct 0.02
# @requiredColumns open,close,high,low
# @supportedTimeframes M15,H1

def run(context):
    return {"signal": "hold"}
'''
    m = parse_strategy_metadata(src)
    assert m.strategy_type == "SignalStrategy"
    assert m.name == "MA Crossover Basic"
    assert "EURUSD" in m.description
    assert len(m.parameters) == 2
    assert m.parameters[0]["key"] == "fast_len"
    assert m.risk_defaults["maxRiskPct"] == "0.01"
    assert m.required_columns == ["open", "close", "high", "low"]
    assert m.supported_timeframes == ["M15", "H1"]


def test_missing_strategy_type_warning():
    m = parse_strategy_metadata("# hello\nx=1\n")
    assert "strategyType" in "".join(m.warnings)


def test_empty():
    m = parse_strategy_metadata("")
    assert m.strategy_type == ""
