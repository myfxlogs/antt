import { useState } from 'react';
import { Card, Descriptions, Typography } from 'antd';
import { useTranslation } from 'react-i18next';
import { formatScoreComponentValue } from './strategyExperimentScoreFormat';

const { Text } = Typography;

export function ExperimentScoreComponentsPanel({ components }: { components?: Record<string, unknown> }) {
  const { t } = useTranslation();
  const [collapsed, setCollapsed] = useState(false);
  if (!components || Object.keys(components).length === 0) {
    return <Text type="secondary">{t('strategy.experimentWorkspace.scoreComponentsEmpty')}</Text>;
  }
  const preferred = [
    'score_version',
    'primary_score',
    'regime_fit',
    'sharpe_part',
    'drawdown_part',
    'win_rate_part',
    'profit_factor_part',
    'return_part',
    'sample_penalty',
    'detected_regime',
    'regime_skipped',
    'total_trades',
    'error',
  ];
  const keys = [...new Set([...preferred.filter(k => k in components), ...Object.keys(components).sort()])];
  return (
    <Card
      title={
        <div
          onClick={() => setCollapsed(v => !v)}
          style={{ cursor: 'pointer', userSelect: 'none', margin: '-16px -24px', padding: '16px 24px' }}
        >
          {t('strategy.experimentWorkspace.scoreComponentsTitle')}
        </div>
      }
    >
      {!collapsed && (
        <Descriptions size="small" bordered column={1}>
          {keys.map(k => (
            <Descriptions.Item key={k} label={k}>
              {formatScoreComponentValue(components[k])}
            </Descriptions.Item>
          ))}
        </Descriptions>
      )}
    </Card>
  );
}
