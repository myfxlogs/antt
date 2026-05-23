import React from 'react';
import { Card, Row, Col, Typography } from 'antd';
import { useNavigate } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import {
  DatabaseOutlined, LineChartOutlined, ExperimentOutlined,
  FileTextOutlined, BulbOutlined, AppstoreOutlined,
  ThunderboltOutlined, SafetyCertificateOutlined, NodeIndexOutlined,
  BookOutlined, CodeOutlined, GlobalOutlined,
} from '@ant-design/icons';

const { Paragraph, Text } = Typography;

const WorkspacesPage: React.FC = () => {
  const { t } = useTranslation();
  const navigate = useNavigate();

  const cards = [
    { key: 'datasets', icon: <DatabaseOutlined />, titleKey: 'research.tabs.datasets', descKey: 'research.tabContext.datasets' },
    { key: 'universes', icon: <GlobalOutlined />, titleKey: 'research.tabs.universes', descKey: 'research.tabContext.universes' },
    { key: 'hypotheses', icon: <BulbOutlined />, titleKey: 'research.tabs.hypotheses', descKey: 'research.tabContext.hypotheses' },
    { key: 'feature-sets', icon: <AppstoreOutlined />, titleKey: 'research.tabs.featureSets', descKey: 'research.tabContext.featureSets' },
    { key: 'factors', icon: <LineChartOutlined />, titleKey: 'research.tabs.factors', descKey: 'research.tabContext.factors' },
    { key: 'signals', icon: <ThunderboltOutlined />, titleKey: 'research.tabs.signals', descKey: 'research.tabContext.signals' },
    { key: 'models', icon: <ExperimentOutlined />, titleKey: 'research.tabs.models', descKey: 'research.tabContext.models' },
    { key: 'experiments', icon: <ExperimentOutlined />, titleKey: 'research.tabs.experiments', descKey: 'research.tabContext.experiments' },
    { key: 'reports', icon: <FileTextOutlined />, titleKey: 'research.tabs.reports', descKey: 'research.tabContext.reports' },
    { key: 'paper-trading', icon: <SafetyCertificateOutlined />, titleKey: 'research.tabs.paperTrading', descKey: 'research.tabContext.paperTrading' },
    { key: 'governance', icon: <SafetyCertificateOutlined />, titleKey: 'research.tabs.governance', descKey: 'research.tabContext.governance' },
    { key: 'lineage', icon: <NodeIndexOutlined />, titleKey: 'research.tabs.lineage', descKey: 'research.tabContext.lineage' },
    { key: 'catalog', icon: <BookOutlined />, titleKey: 'research.tabs.catalog', descKey: 'research.tabContext.catalog' },
    { key: 'notebook', icon: <CodeOutlined />, titleKey: 'research.tabs.notebook', descKey: 'research.tabContext.notebook' },
  ];

  return (
    <div style={{ padding: 16 }}>
      <Paragraph style={{ marginBottom: 16 }}>
        <Text strong style={{ fontSize: 16 }}>{t('research.tabs.workspaces')}</Text>
        <br /><Text type="secondary">{t('research.tabContext.workspaces')}</Text>
      </Paragraph>
      <Row gutter={[16, 16]}>
        {cards.map(c => (
          <Col xs={24} sm={12} md={8} lg={6} key={c.key}>
            <Card hoverable onClick={() => navigate(`/research/${c.key}`)} style={{ height: '100%' }}>
              <div style={{ fontSize: 28, color: '#1677ff', marginBottom: 8 }}>{c.icon}</div>
              <Text strong>{t(c.titleKey)}</Text>
              <Paragraph type="secondary" style={{ marginTop: 8, fontSize: 12 }}>{t(c.descKey)}</Paragraph>
            </Card>
          </Col>
        ))}
      </Row>
    </div>
  );
};

export default WorkspacesPage;
