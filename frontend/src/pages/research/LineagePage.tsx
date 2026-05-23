import React, { useState, useEffect, useCallback } from 'react';
import { Card, Table, Tag, Typography, Select, Space, Button, Empty } from 'antd';
import { ReloadOutlined, NodeIndexOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import { researchClient } from '@/modules/research/client/research';
import { deferEffect } from '@/pages/strategy/lib/deferEffect';

const { Text } = Typography;

const kindColors: Record<string, string> = {
  raw: 'default', cleaned: 'cyan', feature: 'blue', factor: 'purple',
  signal: 'orange', model: 'volcano', strategy: 'green', live: 'red',
};

const LineagePage: React.FC = () => {
  const { t } = useTranslation();

  const [subjectKind, setSubjectKind] = useState<string>('factor');
  const [subjectId, setSubjectId] = useState<string>('');
  const [nodes, setNodes] = useState<any[]>([]);
  const [edges, setEdges] = useState<any[]>([]);
  const [loading, setLoading] = useState(false);

  // ── Available subjects for picker ──
  const [subjects, setSubjects] = useState<{ value: string; label: string }[]>([]);
  const [subjLoading, setSubjLoading] = useState(false);
  const fetchSubjects = useCallback(async () => {
    setSubjLoading(true);
    try {
      if (subjectKind === 'factor') {
        const r = await researchClient.factor.listFactors({ limit: 200 });
        setSubjects((r.factors || []).map((f: any) => ({ value: f.factorId, label: `${f.factorId} (${f.status})` })));
      } else if (subjectKind === 'signal') {
        const r = await researchClient.signal.listSignals({ limit: 200 });
        setSubjects((r.signals || []).map((s: any) => ({ value: s.signalId, label: `${s.signalId} (${s.status})` })));
      } else if (subjectKind === 'model') {
        const r = await researchClient.model.listModels({ limit: 200 });
        setSubjects((r.models || []).map((m: any) => ({ value: m.modelId, label: `${m.modelId} (${m.status})` })));
      }
    } catch { setSubjects([]); }
    setSubjLoading(false);
  }, [subjectKind]);
  useEffect(() => { deferEffect(fetchSubjects); }, [fetchSubjects]);

  const fetchLineage = useCallback(async () => {
    if (!subjectId) { setNodes([]); setEdges([]); return; }
    setLoading(true);
    try {
      const r = await researchClient.lineage.traceLineage({ subjectKind, subjectId });
      setNodes(r.nodes || []);
      setEdges(r.edges || []);
    } catch { setNodes([]); setEdges([]); }
    setLoading(false);
  }, [subjectKind, subjectId]);
  useEffect(() => { deferEffect(fetchLineage); }, [fetchLineage]);

  // Build edge lookup for parent→child rendering
  const edgeMap = new Map<string, string[]>();
  edges.forEach(e => { const t = edgeMap.get(e.fromId) || []; t.push(e.toId); edgeMap.set(e.fromId, t); });
  const nodeMap = new Map<string, any>();
  nodes.forEach(n => nodeMap.set(n.id, n));

  // Find root nodes (no incoming edges)
  const childIds = new Set(edges.map(e => e.toId));
  const rootNodes = nodes.filter(n => !childIds.has(n.id));

  const renderChain = (nodeId: string): React.ReactNode => {
    const node = nodeMap.get(nodeId);
    if (!node) return null;
    const children = edgeMap.get(nodeId) || [];
    return (
      <div key={nodeId} style={{ marginLeft: 16, marginBottom: 4 }}>
        <Space size={4}>
          <NodeIndexOutlined style={{ color: kindColors[node.kind] ? '#1677ff' : '#8c8c8c' }} />
          <Tag color={kindColors[node.kind] || 'default'}>{node.kind}</Tag>
          <Text code>{node.name || node.id?.slice(0, 8)}</Text>
          <Text type="secondary" style={{ fontSize: 11 }}>
            {node.dataHash ? `hash:${node.dataHash.slice(0, 8)}` : ''}
            {node.gitCommit ? ` git:${node.gitCommit.slice(0, 7)}` : ''}
          </Text>
        </Space>
        {children.length > 0 && <div style={{ borderLeft: '1px solid #d9d9d9', marginLeft: 8, paddingLeft: 8 }}>
          {children.map(c => renderChain(c))}
        </div>}
      </div>
    );
  };

  return (
    <div>
      <Card size="small" style={{ marginBottom: 12 }}>
        <Space>
          <Select value={subjectKind} onChange={(v: string) => { setSubjectKind(v); setSubjectId(''); setNodes([]); setEdges([]); }}
            style={{ width: 120 }} options={[
              { value: 'factor', label: 'Factor' },
              { value: 'signal', label: 'Signal' },
              { value: 'model', label: 'Model' },
            ]} />
          <Select value={subjectId} onChange={(v: string) => setSubjectId(v)}
            style={{ minWidth: 280 }} placeholder={t('research.lineage.selectSubject', '选择主体')}
            options={subjects} loading={subjLoading} showSearch allowClear />
          <Button icon={<ReloadOutlined />} onClick={fetchLineage} loading={loading}
            disabled={!subjectId}>
            {t('research.lineage.trace', '追溯')}
          </Button>
        </Space>
      </Card>

      {nodes.length === 0 ? (
        <Empty image={<NodeIndexOutlined style={{ fontSize: 48, color: '#1677ff' }} />}
          description={t('research.lineage.empty', '选择研究主体追溯全链路血缘：raw → cleaned → feature → factor → signal → model → strategy → live')} />
      ) : (
        <>
          <div style={{ marginBottom: 12 }}>
            <Text strong>{t('research.lineage.chain', '血缘链路')}</Text>
            <Text type="secondary" style={{ marginLeft: 8 }}>{nodes.length} {t('research.lineage.nodes', '节点')} / {edges.length} {t('research.lineage.edges', '边')}</Text>
          </div>
          <Card size="small" style={{ maxHeight: 500, overflow: 'auto' }}>
            {rootNodes.map(n => renderChain(n.id))}
          </Card>

          <Table size="small" style={{ marginTop: 12 }} dataSource={nodes} rowKey="id" columns={[
            { title: t('research.lineage.nodeId', '节点'), dataIndex: 'id', width: 120, render: (v: string) => <Text code copyable>{v?.slice(0, 8)}</Text> },
            { title: t('research.lineage.kind', '类型'), dataIndex: 'kind', width: 80, render: (v: string) => <Tag color={kindColors[v] || 'default'}>{v}</Tag> },
            { title: t('research.lineage.name', '名称'), dataIndex: 'name' },
            { title: 'Git Commit', dataIndex: 'gitCommit', width: 100, render: (v: string) => v ? <Text code>{v?.slice(0, 7)}</Text> : '-' },
          ]} />
        </>
      )}
    </div>
  );
};
export default LineagePage;
