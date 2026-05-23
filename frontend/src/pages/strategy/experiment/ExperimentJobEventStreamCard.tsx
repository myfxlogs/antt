import { useState } from 'react';
import { Card, List, Progress, Space, Tag, Typography } from 'antd';
import { useTranslation } from 'react-i18next';
import type { JobEvent } from '@/client/job';

const { Text } = Typography;

export function ExperimentJobEventStreamCard({ jobId, events, defaultCollapsed = false }: { jobId?: string; events: JobEvent[]; defaultCollapsed?: boolean }) {
  const { t } = useTranslation();
  const [collapsed, setCollapsed] = useState(defaultCollapsed);
  const latestEvent = events[events.length - 1];
  const progressPercent = Math.round((latestEvent?.progress || 0) * 100);

  return (
    <Card
      title={
        <div
          onClick={() => setCollapsed(v => !v)}
          style={{ cursor: 'pointer', userSelect: 'none', margin: '-16px -24px', padding: '16px 24px' }}
        >
          {t('strategy.experimentWorkspace.jobStream.title')}
        </div>
      }
    >
      {!collapsed && (
        jobId ? (
          <div className="space-y-3">
            <Progress percent={progressPercent} size="small" />
            <List
              size="small"
              dataSource={events}
              locale={{ emptyText: t('strategy.experimentWorkspace.jobStream.emptyText') }}
              renderItem={event => {
                const p = event.payload as Record<string, unknown> | undefined;
                const phase = p && typeof p.phase === 'string' ? String(p.phase) : '';
                const state = p && typeof p.state === 'string' ? String(p.state) : '';
                const ver = p && p.payload_schema_version != null ? String(p.payload_schema_version) : '';
                const idx = p && p.candidate_index != null ? String(p.candidate_index) : '';
                const tot = p && p.candidate_total != null ? String(p.candidate_total) : '';
                const metaBits: string[] = [];
                if (ver) metaBits.push(`${t('strategy.experimentWorkspace.jobStream.schema')}:${ver}`);
                if (idx && tot) metaBits.push(`${t('strategy.experimentWorkspace.jobStream.candidateIdx')}:${idx}/${tot}`);
                const phaseHint = phase ? ` ${phase}${state ? `/${state}` : ''}` : '';
                return (
                  <List.Item>
                    <Space wrap>
                      <Tag>{event.type}</Tag>
                      <Text>{event.stage || '-'}</Text>
                      <Text type="secondary">
                        {(event.message || event.status) + phaseHint}
                        {metaBits.length ? ` · ${metaBits.join(' · ')}` : ''}
                      </Text>
                    </Space>
                  </List.Item>
                );
              }}
            />
          </div>
        ) : (
          <Text type="secondary">{t('strategy.experimentWorkspace.jobStream.selectExperimentHint')}</Text>
        )
      )}
    </Card>
  );
}
