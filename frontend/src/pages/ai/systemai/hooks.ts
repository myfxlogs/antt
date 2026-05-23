import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { message } from 'antd'
import {
  clearSystemAISecret,
  discoverSystemAIModels,
  listSystemAIConfigs,
  updateSystemAIConfig,
  updateSystemAISecret,
  validateSystemAI,
} from './api'
import { OFFICIAL_PROVIDER_BASE_URLS, PROVIDER_DEFAULTS, toFriendlyDiscoverMessage } from './constants'
import type { AIConfig } from './model'

export function useSystemAIPage() {
  const { t } = useTranslation()
  const [configs, setConfigs] = useState<AIConfig[]>([])
  const [loading, setLoading] = useState(true)
  const [savingConfig, setSavingConfig] = useState(false)
  const [savingSecret, setSavingSecret] = useState(false)
  const [selectedProviderId, setSelectedProviderId] = useState('')
  const [draft, setDraft] = useState<AIConfig | null>(null)
  const [secretInput, setSecretInput] = useState('')
  const [notice, setNotice] = useState('')
  const [error, setError] = useState('')
  const [validated, setValidated] = useState(false)
  const [validating, setValidating] = useState(false)
  const [discovering, setDiscovering] = useState(false)
  const [lastAutoDiscoverKey, setLastAutoDiscoverKey] = useState('')
  const [lastAutoSavedSecretKey, setLastAutoSavedSecretKey] = useState('')
  // 与 draft.models 严格分离：discoveredModels 仅作下拉「建议项」，
  // 不会写回 system_ai_configs.models（那是用户「已启用模型」的策划清单）。
  const [discoveredModels, setDiscoveredModels] = useState<string[]>([])

  const isCustomProvider = (providerId: string) =>
    providerId === 'openai_compatible' || providerId.startsWith('openai_compatible_')

  const validateBaseURL = (value: string): string | null => {
    const input = value.trim()
    if (!input) return '__DISCOVER_BASE_URL_EMPTY__'
    let parsed: URL
    try {
      parsed = new URL(input)
    } catch {
      return 'base url format invalid'
    }
    if (parsed.protocol !== 'http:' && parsed.protocol !== 'https:') {
      return 'base url format invalid'
    }
    return null
  }

  const persistDraftConfig = async (cfg: AIConfig) => {
    if (isCustomProvider(cfg.provider_id) && !cfg.name.trim()) {
      throw new Error(t('ai.systemAI.customProvider.nameRequired', { defaultValue: '请先填写自定义厂商名称' }))
    }
    await updateSystemAIConfig(cfg.provider_id, {
      name: cfg.name,
      base_url: cfg.base_url,
      organization: cfg.organization,
      models: cfg.models,
      default_model: cfg.default_model,
      temperature: cfg.temperature,
      timeout_seconds: cfg.timeout_seconds,
      max_tokens: cfg.max_tokens,
      purposes: cfg.purposes,
      primary_for: cfg.primary_for,
      enabled: cfg.enabled,
    })
  }

  const fetchConfigs = useCallback(async (): Promise<AIConfig[]> => {
    const json = await listSystemAIConfigs()
    const items = json.items || []
    setConfigs(items)
    return items
  }, [])

  const load = useCallback(async () => {
    await Promise.resolve()
    setLoading(true)
    try {
      await fetchConfigs()
    } catch (err) {
      console.error('failed to load ai configs', err)
      setError('加载配置失败')
    } finally {
      setLoading(false)
    }
  }, [fetchConfigs])

  // 静默刷新：不触发全局 loading，仅同步最新 configs
  const silentReload = async () => {
    try {
      await fetchConfigs()
    } catch (err) {
      console.error('failed to silently reload ai configs', err)
    }
  }

  useEffect(() => {
    void Promise.resolve().then(() => {
      void load()
    })
  }, [load])

  const selectedConfig = useMemo(
    () => configs.find((c) => c.provider_id === selectedProviderId) || null,
    [configs, selectedProviderId],
  )

  const prevProviderIdRef = useRef<string>('')
  useEffect(() => {
    const nextId = selectedConfig?.provider_id || ''
    const providerChanged = nextId !== prevProviderIdRef.current
    prevProviderIdRef.current = nextId

    void Promise.resolve().then(() => {
      if (!selectedConfig) {
        setDraft((prev) => prev?.provider_id === selectedProviderId ? prev : null)
      } else if (providerChanged) {
        const fixedBase = OFFICIAL_PROVIDER_BASE_URLS[selectedConfig.provider_id]
        const enforcedBase = isCustomProvider(selectedConfig.provider_id)
          ? (selectedConfig.base_url || '')
          : (fixedBase || '')
        const defaults = PROVIDER_DEFAULTS[selectedConfig.provider_id] || { timeout_seconds: 300, max_tokens: 4096 }
        setDraft({
          ...selectedConfig,
          base_url: enforcedBase,
          // Fill provider-specific defaults when the stored value is zero/unset
          timeout_seconds: selectedConfig.timeout_seconds || defaults.timeout_seconds,
          max_tokens: selectedConfig.max_tokens || defaults.max_tokens,
        })
      } else {
        setDraft((prev) => (prev ? {
          ...prev,
          has_secret: selectedConfig.has_secret,
          updated_at: selectedConfig.updated_at,
          models: prev.models && prev.models.length > 0 ? prev.models : selectedConfig.models,
        } : prev))
      }

      if (providerChanged) {
        setSecretInput('')
        setNotice('')
        setError('')
        setValidated(false)
        setLastAutoSavedSecretKey('')
      }
    })
  }, [selectedConfig, selectedProviderId])

  useEffect(() => {
    if (!draft) return
    const secret = secretInput.trim()
    if (!secret) return
    const key = `${draft.provider_id}|${secret}`
    if (key === lastAutoSavedSecretKey) return

    const timer = setTimeout(async () => {
      if (isCustomProvider(draft.provider_id) && !draft.name.trim()) {
        setError(t('ai.systemAI.customProvider.nameRequired', { defaultValue: '请先填写自定义厂商名称' }))
        return
      }
      setSavingSecret(true)
      try {
        await updateSystemAISecret(draft.provider_id, secret)
        setLastAutoSavedSecretKey(key)
        setError('')
        setValidated(false)
        setDraft((prev) => prev ? { ...prev, has_secret: true } : prev)
        setLastAutoDiscoverKey('')
        message.success(t('ai.settings.messages.secretSaved', { defaultValue: '密钥已保存，正在自动发现模型...' }))
        void silentReload()
      } catch (e) {
        const msg = e instanceof Error ? e.message : t('ai.settings.messages.secretSaveFailed', { defaultValue: '密钥自动保存失败' })
        setError(msg)
        message.error(msg)
      } finally {
        setSavingSecret(false)
      }
    }, 700)
    return () => clearTimeout(timer)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [draft?.provider_id, secretInput, lastAutoSavedSecretKey])

  useEffect(() => {
    if (!draft) return
    const base = (draft.base_url || '').trim()
    if (!base) return
    if (!draft.has_secret && !secretInput.trim()) return
    const key = `${draft.provider_id}|${base}|${draft.has_secret ? 'saved' : 'pending'}`
    if (key === lastAutoDiscoverKey) return

    const timer = setTimeout(async () => {
      setDiscovering(true)
      try {
        const baseError = validateBaseURL(base)
        if (baseError) {
          setError(toFriendlyDiscoverMessage(baseError, t))
          return
        }
        await persistDraftConfig(draft)
        const body = await discoverSystemAIModels(draft.provider_id)
        const models = (body?.models || []) as string[]
        if (models.length > 0) {
          setDiscoveredModels(models)
          setDraft((prev) => {
            if (!prev) return prev
            const next = { ...prev }
            if (!(next.default_model || '').trim()) {
              next.default_model = body?.default_model || models[0]
            }
            // Auto-fill suggested limits from provider discovery
            if (body?.suggested_max_tokens && body.suggested_max_tokens > 0 && !next.max_tokens) {
              next.max_tokens = body.suggested_max_tokens
            }
            if (body?.suggested_timeout_seconds && body.suggested_timeout_seconds > 0 && !next.timeout_seconds) {
              next.timeout_seconds = body.suggested_timeout_seconds
            }
            return next
          })
          const parts: string[] = [t('ai.settings.messages.modelsDiscovered', { count: models.length, defaultValue: `已自动发现 ${models.length} 个模型` })]
          if (body?.suggested_max_tokens && body.suggested_max_tokens > 0) {
            parts.push(t('ai.settings.messages.suggestedMaxTokens', { value: body.suggested_max_tokens, defaultValue: `建议 Max Tokens: ${body.suggested_max_tokens}` }))
          }
          if (body?.suggested_timeout_seconds && body.suggested_timeout_seconds > 0) {
            parts.push(t('ai.settings.messages.suggestedTimeout', { value: body.suggested_timeout_seconds, defaultValue: `建议 Timeout: ${body.suggested_timeout_seconds}s` }))
          }
          setNotice(parts.join('，'))
          setError('')
          setValidated(false)
          setLastAutoDiscoverKey(key)
        }
      } catch (e) {
        const msg = e instanceof Error ? e.message : t('ai.settings.discoverErrors.generic')
        setError(toFriendlyDiscoverMessage(msg, t))
      } finally {
        setDiscovering(false)
      }
    }, 700)

    return () => clearTimeout(timer)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [draft?.provider_id, draft?.base_url, draft?.has_secret, secretInput, lastAutoDiscoverKey])

  const [lastAutoValidateKey, setLastAutoValidateKey] = useState('')
  useEffect(() => {
    if (!draft) return
    const model = (draft.default_model || '').trim()
    if (!model) return
    if (!(draft.has_secret || secretInput.trim())) return
    const baseError = validateBaseURL(draft.base_url)
    if (baseError) return
    const key = `${draft.provider_id}|${draft.base_url}|${model}`
    if (key === lastAutoValidateKey) return

    const timer = setTimeout(async () => {
      setLastAutoValidateKey(key)
      setValidating(true)
      try {
        await persistDraftConfig(draft)
        if (secretInput.trim()) {
          await updateSystemAISecret(draft.provider_id, secretInput.trim())
        }
        const body = await validateSystemAI(draft.provider_id)
        setValidated(true)
        setNotice(`已自动验证：发现 ${body.model_count ?? 0} 个模型`)
        setError('')
      } catch (e) {
        const msg = e instanceof Error ? e.message : t('ai.settings.messages.validateFailed')
        setValidated(false)
        setError(toFriendlyDiscoverMessage(msg, t))
      } finally {
        setValidating(false)
      }
    }, 500)
    return () => clearTimeout(timer)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [draft?.provider_id, draft?.base_url, draft?.default_model, draft?.has_secret, secretInput, lastAutoValidateKey])

  const saveConfig = async () => {
    if (!draft) return
    setSavingConfig(true)
    try {
      await persistDraftConfig(draft)
      setConfigs((prev) => prev.some((item) => item.provider_id === draft.provider_id) ? prev.map((item) => item.provider_id === draft.provider_id ? draft : item) : [...prev, draft])
      setNotice('')
      setError('')
      message.success(t('ai.settings.messages.configSaved', { defaultValue: '配置已保存' }))
      void silentReload()
    } catch (e) {
      const msg = e instanceof Error ? e.message : t('ai.settings.messages.configSaveFailed', { defaultValue: '配置保存失败' })
      setError(msg)
      message.error(msg)
      throw e
    } finally {
      setSavingConfig(false)
    }
  }

  const startNewCustomProviderDraft = () => {
    const providerId = `openai_compatible_${Date.now().toString(36)}`
    const defaults = PROVIDER_DEFAULTS['openai_compatible'] || { timeout_seconds: 300, max_tokens: 4096 }
    const cfg: AIConfig = {
      provider_id: providerId,
      name: '',
      base_url: '',
      organization: '',
      models: [],
      default_model: '',
      temperature: 0.2,
      timeout_seconds: defaults.timeout_seconds,
      max_tokens: defaults.max_tokens,
      purposes: [],
      primary_for: [],
      enabled: false,
      has_secret: false,
      updated_at: '',
    }
    prevProviderIdRef.current = providerId
    setConfigs((prev) => prev.some((item) => item.provider_id === providerId) ? prev : [...prev, cfg])
    setSelectedProviderId(providerId)
    setDraft(cfg)
    setSecretInput('')
    setDiscoveredModels([])
    setValidated(false)
    message.info(t('ai.systemAI.customProvider.fillNameFirst', { defaultValue: '请先填写厂商名称，再保存这个自定义模型服务。' }))
    setError('')
  }

  // setEnabled toggles the current draft's `enabled` and persists immediately.
  // Each provider has its own row in system_ai_configs, so flipping one provider
  // never touches the others — this lets users enable several providers in
  // sequence without losing the toggle on tab switches. Mirrors the secret /
  // model auto-save flows above.
  const setEnabled = async (next: boolean) => {
    if (!draft) return
    const optimistic = { ...draft, enabled: next }
    setDraft(optimistic)
    setSavingConfig(true)
    try {
      await persistDraftConfig(optimistic)
      setNotice('')
      setError('')
      message.success(next
        ? t('ai.settings.messages.providerEnabled', { defaultValue: '已启用' })
        : t('ai.settings.messages.providerDisabled', { defaultValue: '已停用' }))
      void silentReload()
    } catch (e) {
      setDraft((prev) => prev ? { ...prev, enabled: !next } : prev)
      const msg = e instanceof Error ? e.message : t('ai.settings.messages.toggleFailed', { defaultValue: '更新启用状态失败' })
      setError(msg)
      message.error(msg)
    } finally {
      setSavingConfig(false)
    }
  }

  const clearSecret = async () => {
    if (!draft) return
    setSavingSecret(true)
    const removedProviderId = draft.provider_id
    const removeCustomProvider = removedProviderId.startsWith('openai_compatible_')
    const removeLocalCustomProvider = () => {
      const nextConfigs = configs.filter((cfg) => cfg.provider_id !== removedProviderId)
      const nextSelected = nextConfigs.find((cfg) => cfg.provider_id === 'openai_compatible') || nextConfigs[0] || null
      setConfigs(nextConfigs)
      setSelectedProviderId(nextSelected?.provider_id || '')
      setDraft(nextSelected)
      setSecretInput('')
      setLastAutoSavedSecretKey('')
      setLastAutoDiscoverKey('')
      setDiscoveredModels([])
      message.success(t('ai.systemAI.customProvider.deleted', { defaultValue: '自定义厂商已删除' }))
      setError('')
      setValidated(false)
      void silentReload()
    }
    try {
      await clearSystemAISecret(removedProviderId)
      if (removeCustomProvider) {
        removeLocalCustomProvider()
        return
      }
      const resetBaseURL = OFFICIAL_PROVIDER_BASE_URLS[draft.provider_id] || ''
      const defaults = PROVIDER_DEFAULTS[draft.provider_id] || { timeout_seconds: 300, max_tokens: 4096 }
      await updateSystemAIConfig(draft.provider_id, {
        name: draft.name,
        base_url: resetBaseURL,
        organization: '',
        models: [],
        default_model: '',
        temperature: 0.2,
        timeout_seconds: defaults.timeout_seconds,
        max_tokens: defaults.max_tokens,
        purposes: draft.purposes || [],
        primary_for: [],
        enabled: false,
      })
      setSecretInput('')
      setLastAutoSavedSecretKey('')
      setLastAutoDiscoverKey('')
      setDiscoveredModels([])
      setDraft((prev) => prev ? {
        ...prev,
        base_url: resetBaseURL,
        organization: '',
        models: [],
        default_model: '',
        temperature: 0.2,
        timeout_seconds: defaults.timeout_seconds,
        max_tokens: defaults.max_tokens,
        primary_for: [],
        enabled: false,
        has_secret: false,
      } : prev)
      message.success(t('ai.settings.messages.secretDeleted', { defaultValue: '密钥已删除，厂商配置已恢复默认' }))
      setError('')
      setValidated(false)
      void silentReload()
    } catch (e) {
      const msg = e instanceof Error ? e.message : String(e)
      if (removeCustomProvider && (msg.includes('404') || msg.toLowerCase().includes('not found'))) {
        removeLocalCustomProvider()
        return
      }
      setError(msg || t('ai.settings.messages.secretDeleteFailed', { defaultValue: '删除密钥失败' }))
      message.error(msg || t('ai.settings.messages.secretDeleteFailed', { defaultValue: '删除密钥失败' }))
    } finally {
      setSavingSecret(false)
    }
  }

  const validateConnection = async () => {
    if (!draft) return
    setValidating(true)
    try {
      const baseError = validateBaseURL(draft.base_url)
      if (baseError) {
        setValidated(false)
        setError(toFriendlyDiscoverMessage(baseError, t))
        return
      }
      await persistDraftConfig(draft)
      if (secretInput.trim()) {
        await updateSystemAISecret(draft.provider_id, secretInput.trim())
      }
      const body = await validateSystemAI(draft.provider_id)
      setValidated(true)
      setNotice(`验证通过：发现 ${body.model_count ?? 0} 个模型`)
      setError('')
    } catch (e) {
      const msg = e instanceof Error ? e.message : '验证失败'
      setValidated(false)
      if (msg.includes('401/403') && !draft.has_secret && !secretInput.trim()) {
        setError('验证失败：当前厂商通常需要 API Key。请先填写并保存密钥，再重试验证连接。')
      } else {
        setError(toFriendlyDiscoverMessage(msg, t))
      }
    } finally {
      setValidating(false)
    }
  }

  return {
    configs,
    loading,
    savingConfig,
    savingSecret,
    selectedProviderId,
    setSelectedProviderId,
    draft,
    setDraft,
    secretInput,
    setSecretInput,
    notice,
    error,
    validated,
    setValidated,
    validating,
    discovering,
    setLastAutoDiscoverKey,
    load,
    saveConfig,
    startNewCustomProviderDraft,
    setEnabled,
    clearSecret,
    validateConnection,
    discoveredModels,
  }
}
