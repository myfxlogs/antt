import { useState } from 'react';
import { Card, Table } from 'antd';
import { useTranslation } from 'react-i18next';
import type { StrategyExperiment } from '@/client/strategyExperiment';
import { formatFeatureCell, parseRegimeSnapshot } from './strategyExperimentRegime';

export function ExperimentDetectedRegimeFeaturesCard({ experiment, defaultCollapsed = false }: { experiment: StrategyExperiment; defaultCollapsed?: boolean }) {
  const { t } = useTranslation();
  const [collapsed, setCollapsed] = useState(defaultCollapsed);
  const raw = String(experiment.detectedRegimeSnapshotJson || '').trim();
  if (!raw) return null;
  const parsed = parseRegimeSnapshot(raw);
  if (!parsed.ok) return null;
  const d = parsed.data;
  const featRows = Object.keys(d.features)
    .sort()
    .map(k => ({ key: k, value: formatFeatureCell(d.features[k]) }));
  if (featRows.length === 0) return null;

  return (
    <Card
      title={
        <div
          onClick={() => setCollapsed(v => !v)}
          style={{ cursor: 'pointer', userSelect: 'none', margin: '-16px -24px', padding: '16px 24px' }}
        >
          {t('strategy.experimentWorkspace.detectedRegime.featuresTableTitle')}
        </div>
      }
    >
      {!collapsed && (
        <Table
          size="small"
          pagination={false}
          rowKey="key"
          dataSource={featRows}
          columns={[
            { title: t('strategy.experimentWorkspace.detectedRegime.featureKey'), dataIndex: 'key', width: '38%' },
            { title: t('strategy.experimentWorkspace.detectedRegime.featureValue'), dataIndex: 'value' },
          ]}
        />
      )}
    </Card>
  );
}
