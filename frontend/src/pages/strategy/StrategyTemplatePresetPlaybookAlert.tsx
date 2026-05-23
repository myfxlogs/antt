import { Alert } from 'antd';
import { useTranslation } from 'react-i18next';

export const TEMPLATES_PRESET_PLAYBOOK_LS =
  'anttrader.strategy.templates.playbookPreset.v1.dismissed';

type Props = {
  open: boolean;
  onDismissed: () => void;
};

export function StrategyTemplatePresetPlaybookAlert({ open, onDismissed }: Props) {
  const { t } = useTranslation();
  if (!open) return null;
  return (
    <Alert
      type="info"
      showIcon
      closable
      message={t('strategy.templates.playbookPresetOnly.title')}
      description={
        <div style={{ whiteSpace: 'pre-line' }}>
          {t('strategy.templates.playbookPresetOnly.body')}
        </div>
      }
      onClose={() => {
        try {
          localStorage.setItem(TEMPLATES_PRESET_PLAYBOOK_LS, '1');
        } catch {
          /* ignore */
        }
        onDismissed();
      }}
    />
  );
}
