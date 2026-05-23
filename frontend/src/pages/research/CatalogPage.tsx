import React, { useState, useEffect, useCallback } from 'react';
import { Table, Tag, Typography, Input, Space, Button, message } from 'antd';
import { ReloadOutlined, SearchOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import { researchClient } from '@/modules/research/client/research';
import { deferEffect } from '@/pages/strategy/lib/deferEffect';

const { Text } = Typography;

interface CatalogItem {
  key: string;
  type: string;
  id: string;
  status: string;
  desc: string;
}

const typeColors: Record<string, string> = { factor: 'blue', signal: 'purple', model: 'orange' };
const statusColors: Record<string, string> = { approved: 'green', reviewed: 'gold', draft: 'default', deprecated: 'red' };

const CatalogPage: React.FC = () => {
  const { t } = useTranslation();
  const [q, setQ] = useState('');
  const [items, setItems] = useState<CatalogItem[]>([]);
  const [loading, setLoading] = useState(false);

  const fetchCatalog = useCallback(async () => {
    setLoading(true);
    try {
      const [factorsR, signalsR, modelsR] = await Promise.all([
        researchClient.factor.listFactors({ limit: 200 }),
        researchClient.signal.listSignals({ limit: 200 }),
        researchClient.model.listModels({ limit: 200 }),
      ]);
      const all: CatalogItem[] = [];
      (factorsR.factors || []).forEach((f: any) => {
        if (f.status === 'approved') all.push({ key: `f-${f.factorId}`, type: 'factor', id: f.factorId, status: f.status, desc: f.category || '' });
      });
      (signalsR.signals || []).forEach((s: any) => {
        if (s.status === 'approved') all.push({ key: `s-${s.signalId}`, type: 'signal', id: s.signalId, status: s.status, desc: s.name || '' });
      });
      (modelsR.models || []).forEach((m: any) => {
        if (m.status === 'approved') all.push({ key: `m-${m.modelId}`, type: 'model', id: m.modelId, status: m.status, desc: m.description || '' });
      });
      setItems(all);
    } catch { setItems([]); }
    setLoading(false);
  }, []);
  useEffect(() => { deferEffect(fetchCatalog); }, [fetchCatalog]);

  const filtered = items.filter(i => i.id.includes(q) || i.desc.includes(q));

  return (
    <div>
      <Space style={{ marginBottom: 12 }}>
        <Input prefix={<SearchOutlined />} placeholder={t('research.catalog.search', '搜索产物...')}
          value={q} onChange={e => setQ(e.target.value)} style={{ width: 300 }} allowClear />
        <Button icon={<ReloadOutlined />} onClick={fetchCatalog} loading={loading}>
          {t('research.catalog.refresh', '刷新')}
        </Button>
      </Space>
      <Table size="small" dataSource={filtered} rowKey="key" loading={loading} columns={[
        { title: t('research.catalog.type', '类型'), dataIndex: 'type', width: 80,
          render: (v: string) => <Tag color={typeColors[v] || 'default'}>{v}</Tag> },
        { title: 'ID', dataIndex: 'id',
          render: (v: string) => <Text code copyable>{v}</Text> },
        { title: t('research.catalog.status', '状态'), dataIndex: 'status', width: 100,
          render: (v: string) => <Tag color={statusColors[v] || 'default'}>{v}</Tag> },
        { title: t('research.catalog.description', '描述'), dataIndex: 'desc' },
      ]} />
    </div>
  );
};
export default CatalogPage;
