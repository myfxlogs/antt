import { Form, Typography } from 'antd';
import { useTranslation } from 'react-i18next';
import i18n from '@/i18n';
import type { TemplateParameter } from '@/gen/strategy_template_entity_pb';

const { Text } = Typography;

export function ExperimentWatchParamKeyHint({
  rowIndex,
  templateParamByKey,
}: {
  rowIndex: number;
  templateParamByKey: Map<string, TemplateParameter>;
}) {
  const { t } = useTranslation();
  const form = Form.useFormInstance();
  const paramKey = Form.useWatch(['paramRows', rowIndex, 'paramKey'], form);
  const key = String(paramKey || '').trim();
  const meta = key ? templateParamByKey.get(key) : undefined;

  const lines: string[] = [];
  if (meta?.description?.trim()) {
    lines.push(meta.description.trim());
  } else if (key) {
    const slug = key.toLowerCase().replace(/[^a-z0-9_]/g, '');
    const i18nKey = slug ? `strategy.experimentWorkspace.paramHints.${slug}` : 'strategy.experimentWorkspace.paramHints._generic';
    lines.push(i18n.exists(i18nKey) ? t(i18nKey) : t('strategy.experimentWorkspace.paramHints._generic'));
  }
  const def = String(meta?.default ?? '').trim();
  if (def) lines.push(t('strategy.experimentWorkspace.form.paramTemplateDefaultLine', { value: def }));
  const typ = String(meta?.type ?? '').trim();
  if (typ) lines.push(t('strategy.experimentWorkspace.form.paramTemplateTypeLine', { value: typ }));

  if (lines.length === 0) return null;
  const full = lines.join(' · ');
  return (
    <Text type="secondary" className="!mt-1 block text-left text-xs leading-relaxed break-words">
      {full}
    </Text>
  );
}
