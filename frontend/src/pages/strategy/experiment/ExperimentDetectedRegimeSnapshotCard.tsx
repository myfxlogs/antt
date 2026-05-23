import { useState } from 'react';
import { Alert, Card, Descriptions, Space, Tag, Typography } from 'antd';
import { useTranslation } from 'react-i18next';
import type { StrategyExperiment } from '@/client/strategyExperiment';
import { parseRegimeSnapshot } from './strategyExperimentRegime';

const { Text } = Typography;

export function ExperimentDetectedRegimeSnapshotCard({ experiment, defaultCollapsed = false }: { experiment: StrategyExperiment; defaultCollapsed?: boolean }) {
  const { t } = useTranslation();
  const [collapsed, setCollapsed] = useState(defaultCollapsed);
  const raw = String(experiment.detectedRegimeSnapshotJson || '').trim();
  if (!raw) {
    return (
      <Card title={t('strategy.experimentWorkspace.detectedRegime.title')}>
        <Text type="secondary">{t('strategy.experimentWorkspace.detectedRegime.pending')}</Text>
      </Card>
    );
  }
  const parsed = parseRegimeSnapshot(raw);
  if (!parsed.ok) {
    return (
      <Card title={t('strategy.experimentWorkspace.detectedRegime.title')}>
        <Alert type="warning" showIcon message={t('strategy.experimentWorkspace.detectedRegime.parseError')} />
      </Card>
    );
  }
  const d = parsed.data;

  return (
    <Card
      title={
        <div
          onClick={() => setCollapsed(v => !v)}
          style={{ cursor: 'pointer', userSelect: 'none', margin: '-16px -24px', padding: '16px 24px' }}
        >
          {t('strategy.experimentWorkspace.detectedRegime.title')}
        </div>
      }
    >
      {!collapsed && (
        <>
          {d.skipped ? (
            <Alert
              type="warning"
              showIcon
              style={{ marginBottom: 12 }}
              message={t('strategy.experimentWorkspace.detectedRegime.skipped')}
              description={d.skipReason || undefined}
            />
          ) : null}
          <Descriptions bordered size="small" column={1}>
            <Descriptions.Item label={t('strategy.marketRegimeDetect.descriptions.regime')}>
              {d.regime ? <Tag color="blue">{d.regime}</Tag> : '—'}
            </Descriptions.Item>
            <Descriptions.Item label={t('strategy.marketRegimeDetect.descriptions.confidence')}>
              {(d.confidence * 100).toFixed(1)}%
            </Descriptions.Item>
            <Descriptions.Item label={t('strategy.marketRegimeDetect.descriptions.modelVersion')}>
              {d.modelVersion || '—'}
            </Descriptions.Item>
            <Descriptions.Item label={t('strategy.experimentWorkspace.detectedRegime.windowFrom')}>{d.from || '—'}</Descriptions.Item>
            <Descriptions.Item label={t('strategy.experimentWorkspace.detectedRegime.windowTo')}>{d.to || '—'}</Descriptions.Item>
            <Descriptions.Item label={t('strategy.marketRegimeDetect.descriptions.strategyFamilies')}>
              <Space wrap>
                {d.strategyFamilies.length ? d.strategyFamilies.map(f => <Tag key={f}>{f}</Tag>) : '—'}
              </Space>
            </Descriptions.Item>
          </Descriptions>
        </>
      )}
    </Card>
  );
}
