/** 与 backend `repository.DefaultRegimeConfig` 数值一致，供新建规则模型默认值与 AI 草案上下文。 */
export const DEFAULT_RULE_REGIME_MODEL_CONFIG: Record<string, number> = {
  trend_efficiency_threshold: 0.45,
  trend_return_threshold: 0.01,
  high_volatility_threshold: 0.018,
  average_range_threshold: 0.025,
  confidence_base: 0.5,
  confidence_efficiency_weight: 0.35,
  confidence_volatility_weight: 8,
  confidence_cap: 0.95,
};

export const RULE_MODEL_CONFIG_KEYS = [
  'trend_efficiency_threshold',
  'trend_return_threshold',
  'high_volatility_threshold',
  'average_range_threshold',
  'confidence_base',
  'confidence_efficiency_weight',
  'confidence_volatility_weight',
  'confidence_cap',
] as const;

export function extractRuleConfigFromUnknown(
  raw: Record<string, unknown>,
): Partial<Record<(typeof RULE_MODEL_CONFIG_KEYS)[number], number>> {
  const out: Partial<Record<(typeof RULE_MODEL_CONFIG_KEYS)[number], number>> = {};
  for (const k of RULE_MODEL_CONFIG_KEYS) {
    const v = raw[k];
    if (typeof v === 'number' && Number.isFinite(v)) {
      out[k] = v;
    } else if (typeof v === 'string' && v.trim() !== '') {
      const n = Number(v);
      if (Number.isFinite(n)) out[k] = n;
    }
  }
  return out;
}

/** 从 CodeAssist 返回文本中尽量抽出 JSON 对象（允许外层有说明文字或 markdown 代码块）。 */
export function parseJSONObjectFromAssistText(text: string): Record<string, unknown> | null {
  const t = text.trim();
  if (!t) return null;
  const tryParse = (s: string) => {
    try {
      const o = JSON.parse(s) as unknown;
      return o && typeof o === 'object' && !Array.isArray(o) ? (o as Record<string, unknown>) : null;
    } catch {
      return null;
    }
  };
  const direct = tryParse(t);
  if (direct) return direct;
  const fence = t.match(/```(?:json)?\s*([\s\S]*?)```/i);
  if (fence?.[1]) {
    const inner = tryParse(fence[1].trim());
    if (inner) return inner;
  }
  const brace = t.match(/\{[\s\S]*\}/);
  if (brace) {
    const inner = tryParse(brace[0]);
    if (inner) return inner;
  }
  return null;
}
