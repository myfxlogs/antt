import type { TFunction } from 'i18next'

export const PROVIDER_LINKS: Record<string, string> = {
  openai: 'https://platform.openai.com/api-keys',
  openai_compatible: 'https://platform.openai.com/docs/api-reference/introduction',
  anthropic: 'https://console.anthropic.com/settings/keys',
  deepseek: 'https://platform.deepseek.com/api_keys',
  moonshot: 'https://platform.moonshot.cn/console/api-keys',
  qwen: 'https://bailian.console.aliyun.com/?apiKey=1',
  zhipu: 'https://open.bigmodel.cn/usercenter/apikeys',
}

/** Per-provider sensible defaults for timeout (seconds) and max_tokens.
 *  These are used when creating a new provider draft or resetting config.
 *  Values are based on each provider's documented limits and typical usage. */
export interface ProviderDefaults {
  timeout_seconds: number
  max_tokens: number
}
export const PROVIDER_DEFAULTS: Record<string, ProviderDefaults> = {
  // OpenAI: GPT-4o max output ~16k, but 4096 is a safe default
  openai: { timeout_seconds: 60, max_tokens: 4096 },
  // Anthropic: Claude models support up to 8192 output tokens
  anthropic: { timeout_seconds: 90, max_tokens: 4096 },
  // DeepSeek: max output 8192, but can be slower
  deepseek: { timeout_seconds: 120, max_tokens: 4096 },
  // Qwen (通义千问): max output varies by model, 4096 safe
  qwen: { timeout_seconds: 60, max_tokens: 4096 },
  // Moonshot (Kimi): supports long context, 4096 safe output
  moonshot: { timeout_seconds: 60, max_tokens: 4096 },
  // Zhipu (智谱 GLM): different models have different limits, 4096 safe
  zhipu: { timeout_seconds: 60, max_tokens: 4096 },
  // Custom OpenAI-compatible: conservative defaults
  openai_compatible: { timeout_seconds: 60, max_tokens: 4096 },
}

export const ALL_PURPOSES = ['chat', 'embedding', 'summarizer', 'reasoning']

export const OFFICIAL_PROVIDER_BASE_URLS: Record<string, string> = {
  openai: 'https://api.openai.com/v1',
  anthropic: 'https://api.anthropic.com/v1',
  deepseek: 'https://api.deepseek.com/v1',
  moonshot: 'https://api.moonshot.cn/v1',
  qwen: 'https://dashscope.aliyuncs.com/compatible-mode/v1',
  zhipu: 'https://open.bigmodel.cn/api/paas/v4',
}

const DK = 'ai.settings.discoverErrors'

/** Map upstream / backend error text to a localized message (locale follows UI i18n). */
export function toFriendlyDiscoverMessage(msg: string, t: TFunction): string {
  const lower = msg.toLowerCase()
  if (msg === '__DISCOVER_BASE_URL_EMPTY__' || msg.includes('base_url')) return t(`${DK}.baseUrlRequired`)
  if (msg.includes('base url format invalid')) return t(`${DK}.baseUrlInvalid`)
  if (lower.includes('free-tier exhausted') || lower.includes('freetieronly') || lower.includes('free tier') || lower.includes('free-tier only')) {
    return t(`${DK}.freeTierExhausted`)
  }
  if (
    lower.includes('quota exhausted') ||
    lower.includes('[resource_exhausted]') ||
    lower.includes('status 429') ||
    lower.includes('too many requests') ||
    lower.includes('rate limit')
  ) {
    return t(`${DK}.quotaOrRateLimit`)
  }
  if (lower.includes('status 403') && (lower.includes('quota') || lower.includes('exhaust') || lower.includes('allocation'))) {
    return t(`${DK}.quotaForbidden403`)
  }
  if (msg.includes('unauthorized')) return t(`${DK}.unauthorized`)
  if (msg.includes('endpoint')) return t(`${DK}.endpoint404`)
  if (msg.includes('timeout')) return t(`${DK}.timeout`)
  if (msg.includes('unreachable')) return t(`${DK}.unreachable`)
  if (msg.includes('invalid /models')) return t(`${DK}.invalidModelsResponse`)
  if (msg.includes('no models returned')) return t(`${DK}.noModelsReturned`)
  if (lower.includes('user location is not supported')) return t(`${DK}.providerRegionBlocked`)
  const detail = (msg || '').trim()
  return detail ? t(`${DK}.genericDetail`, { detail }) : t(`${DK}.generic`)
}
