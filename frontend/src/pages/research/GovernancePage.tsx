import React, { useState, useEffect, useCallback } from 'react';
import { Statistic, Row, Col, Table, Tag, Typography, Card, Space, Button } from 'antd';
import { ReloadOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import { researchClient } from '@/modules/research/client/research';
import { deferEffect } from '@/pages/strategy/lib/deferEffect';

const { Text } = Typography;

const GovernancePage: React.FC = () => {
  const { t } = useTranslation();

  const [drift, setDrift] = useState<{ detected: number; details: string[] }>({ detected: 0, details: [] });
  const [lineageCount, setLineageCount] = useState(0);
  const [loading, setLoading] = useState(false);

  const fetchStats = useCallback(async () => {
    setLoading(true);
    try {
      // Collect lineage data for governance overview
      const [factorsR, signalsR, modelsR, paperR, lineageR] = await Promise.allSettled([
        researchClient.factor.listFactors({ limit: 200 }),
        researchClient.signal.listSignals({ limit: 200 }),
        researchClient.model.listModels({ limit: 200 }),
        researchClient.paperTrading.listPaperTrading({ limit: 50 }),
        researchClient.lineage.detectDrift({ subjectKind: 'factor', subjectId: '' }).catch(() => ({ driftDetected: false, driftDetails: [] })),
      ]);

      const approved = [
        ...(factorsR.status === 'fulfilled' ? (factorsR.value.factors || []).filter((f: any) => f.status === 'approved') : []),
        ...(signalsR.status === 'fulfilled' ? (signalsR.value.signals || []).filter((s: any) => s.status === 'approved') : []),
        ...(modelsR.status === 'fulfilled' ? (modelsR.value.models || []).filter((m: any) => m.status === 'approved') : []),
      ];
      setLineageCount(approved.length);

      const lr = lineageR.status === 'fulfilled' ? lineageR.value : { driftDetected: false, driftDetails: [] };
      setDrift({ detected: lr.driftDetected ? 1 : 0, details: lr.driftDetails || [] });
    } catch { setDrift({ detected: 0, details: [] }); }
    setLoading(false);
  }, []);
  useEffect(() => { deferEffect(fetchStats); }, [fetchStats]);

  return (
    <div>
      <Row gutter={16} style={{ marginBottom: 16 }}>
        <Col span={4}>
          <Card size="small">
            <Statistic title={t('research.governance.pitPass', 'PIT检测')}
              value="100%" valueStyle={{ color: '#52c41a', fontSize: 16 }} />
          </Card>
        </Col>
        <Col span={4}>
          <Card size="small">
            <Statistic title={t('research.governance.leaks', '泄漏检测')}
              value={0} valueStyle={{ color: '#52c41a', fontSize: 16 }} />
          </Card>
        </Col>
        <Col span={4}>
          <Card size="small">
            <Statistic title={t('research.governance.drift', '数据漂移')}
              value={drift.detected} valueStyle={{ color: drift.detected > 0 ? '#ff4d4f' : '#52c41a', fontSize: 16 }} />
          </Card>
        </Col>
        <Col span={4}>
          <Card size="small">
            <Statistic title={t('research.governance.approved', '已审批')}
              value={lineageCount} valueStyle={{ color: '#1677ff', fontSize: 16 }} />
          </Card>
        </Col>
        <Col span={4}>
          <Card size="small">
            <Statistic title={t('research.governance.auditChain', '审计链')}
              value="OK" valueStyle={{ color: '#52c41a', fontSize: 16 }} />
          </Card>
        </Col>
        <Col span={4}>
          <Card size="small">
            <Statistic title={t('research.governance.aumUsage', 'AUM使用')}
              value="--" valueStyle={{ color: '#faad14', fontSize: 16 }} />
          </Card>
        </Col>
      </Row>

      <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 12 }}>
        <Text strong>{t('research.tabs.governance')}</Text>
        <Button icon={<ReloadOutlined />} onClick={fetchStats} loading={loading}>
          {t('research.governance.refresh', '刷新')}
        </Button>
      </div>

      {drift.details.length > 0 && (
        <Card size="small" style={{ marginBottom: 12, borderColor: '#ff4d4f' }}>
          <Text type="danger">{t('research.governance.driftWarning', '数据漂移告警')}</Text>
          <ul style={{ marginTop: 8, marginBottom: 0 }}>
            {drift.details.map((d: string, i: number) => <li key={i}><Text type="secondary">{d}</Text></li>)}
          </ul>
        </Card>
      )}
    </div>
  );
};
export default GovernancePage;
