import React from 'react';
import { Tabs, Typography } from 'antd';
import { useNavigate, useLocation } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import ContentContainer from '@/components/layout/ContentContainer';
import DatasetsPage from '@/pages/strategy/DatasetsPage';
import FactorsPage from '@/pages/strategy/FactorsPage';
import ModelsPage from '@/pages/strategy/ModelsPage';
import ReportsPage from '@/pages/strategy/ReportsPage';
import UniversesPage from '@/pages/research/UniversesPage';
import HypothesesPage from '@/pages/research/HypothesesPage';
import SignalsPage from '@/pages/research/SignalsPage';
import FeatureSetsPage from '@/pages/research/FeatureSetsPage';
import ExperimentsPage from '@/pages/research/ExperimentsPage';
import GovernancePage from '@/pages/research/GovernancePage';
import LineagePage from '@/pages/research/LineagePage';
import CatalogPage from '@/pages/research/CatalogPage';
import PaperTradingPage from '@/pages/research/PaperTradingPage';
import NotebookPage from '@/pages/research/NotebookPage';
import WorkspacesPage from '@/pages/research/WorkspacesPage';

const { Paragraph } = Typography;

const TABS = [
  { key: 'workspaces', path: '/research/workspaces', labelKey: 'research.tabs.workspaces', ctxKey: 'research.tabContext.workspaces' },
  { key: 'datasets', path: '/research/datasets', labelKey: 'research.tabs.datasets', ctxKey: 'research.tabContext.datasets' },
  { key: 'universes', path: '/research/universes', labelKey: 'research.tabs.universes', ctxKey: 'research.tabContext.universes' },
  { key: 'hypotheses', path: '/research/hypotheses', labelKey: 'research.tabs.hypotheses', ctxKey: 'research.tabContext.hypotheses' },
  { key: 'featureSets', path: '/research/feature-sets', labelKey: 'research.tabs.featureSets', ctxKey: 'research.tabContext.featureSets' },
  { key: 'factors', path: '/research/factors', labelKey: 'research.tabs.factors', ctxKey: 'research.tabContext.factors' },
  { key: 'signals', path: '/research/signals', labelKey: 'research.tabs.signals', ctxKey: 'research.tabContext.signals' },
  { key: 'models', path: '/research/models', labelKey: 'research.tabs.models', ctxKey: 'research.tabContext.models' },
  { key: 'experiments', path: '/research/experiments', labelKey: 'research.tabs.experiments', ctxKey: 'research.tabContext.experiments' },
  { key: 'reports', path: '/research/reports', labelKey: 'research.tabs.reports', ctxKey: 'research.tabContext.reports' },
  { key: 'paperTrading', path: '/research/paper-trading', labelKey: 'research.tabs.paperTrading', ctxKey: 'research.tabContext.paperTrading' },
  { key: 'governance', path: '/research/governance', labelKey: 'research.tabs.governance', ctxKey: 'research.tabContext.governance' },
  { key: 'lineage', path: '/research/lineage', labelKey: 'research.tabs.lineage', ctxKey: 'research.tabContext.lineage' },
  { key: 'catalog', path: '/research/catalog', labelKey: 'research.tabs.catalog', ctxKey: 'research.tabContext.catalog' },
  { key: 'notebook', path: '/research/notebook', labelKey: 'research.tabs.notebook', ctxKey: 'research.tabContext.notebook' },
];

const ResearchShell: React.FC = () => {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const location = useLocation();
  const pathname = location.pathname;

  const activeKey = TABS.find(t => pathname.startsWith(t.path))?.key || 'workspaces';
  const activeDef = TABS.find(t => t.key === activeKey) || TABS[0];

  const items = TABS.map(d => ({ key: d.key, label: t(d.labelKey) }));

  return (
    <ContentContainer>
      <Tabs activeKey={activeKey} items={items} onChange={key => { const def = TABS.find(d => d.key === key); if (def) navigate(def.path); }}
        style={{ marginBottom: 8 }} tabBarStyle={{ marginBottom: 0 }} />
      <Paragraph type="secondary" style={{ marginBottom: 16, marginTop: 0 }}>{t(activeDef.ctxKey)}</Paragraph>
      {activeKey === 'workspaces' && <WorkspacesPage />}
      {activeKey === 'datasets' && <DatasetsPage />}
      {activeKey === 'universes' && <UniversesPage />}
      {activeKey === 'hypotheses' && <HypothesesPage />}
      {activeKey === 'featureSets' && <FeatureSetsPage />}
      {activeKey === 'factors' && <FactorsPage />}
      {activeKey === 'signals' && <SignalsPage />}
      {activeKey === 'models' && <ModelsPage />}
      {activeKey === 'experiments' && <ExperimentsPage />}
      {activeKey === 'reports' && <ReportsPage />}
      {activeKey === 'paperTrading' && <PaperTradingPage />}
      {activeKey === 'governance' && <GovernancePage />}
      {activeKey === 'lineage' && <LineagePage />}
      {activeKey === 'catalog' && <CatalogPage />}
      {activeKey === 'notebook' && <NotebookPage />}
    </ContentContainer>
  );
};

export default ResearchShell;
