/** Client-side @strategyType peek for default templates (母方案 §8.5 列表筛选). */
export function extractStrategyTypeFromCode(code: string | undefined): string {
  const m = String(code || "").match(/^\s*#\s*@strategyType\s+(\S+)/im);
  return (m?.[1] || "").trim();
}
