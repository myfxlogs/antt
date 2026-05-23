import { useMemo } from 'react';
import { Outlet, useLocation, useNavigate } from 'react-router-dom';
import { Tabs, Typography } from 'antd';
import { useTranslation } from 'react-i18next';
import ContentContainer from '@/components/layout/ContentContainer';
import { isFeatureEnabled, type FeatureToken } from '@/config/features';

const { Paragraph } = Typography;

type TabDef = {
  key: string;
  path: string;
  labelKey: string;
  /** 当前 Tab 下一行叙事说明（WP2.1 / 专项 §5.2 工作台语境） */
  tabContextKey: string;
  match: (pathname: string) => boolean;
  feature: FeatureToken | null;
};

const TAB_DEFS: TabDef[] = [
  {
    key: 'workspace',
    path: '/strategy/workspace',
    labelKey: 'strategy.workspace.tabs.overview',
    tabContextKey: 'strategy.workspace.tabContext.workspace',
    match: (p) =>
      p === '/strategy/workspace' ||
      p === '/strategy' ||
      p.startsWith('/strategy/workspace/template/'),
    feature: null,
  },
  {
    key: 'templates',
    path: '/strategy/templates',
    labelKey: 'strategy.workspace.tabs.templates',
    tabContextKey: 'strategy.workspace.tabContext.templates',
    match: (p) => p.startsWith('/strategy/templates'),
    feature: 'strategy',
  },
  {
    key: 'schedules',
    path: '/strategy/schedules',
    labelKey: 'strategy.workspace.tabs.schedules',
    tabContextKey: 'strategy.workspace.tabContext.schedules',
    match: (p) =>
      p.startsWith('/strategy/schedules'),
    feature: 'strategy',
  },
  {
    key: 'experiments',
    path: '/strategy/experiments',
    labelKey: 'strategy.workspace.tabs.experiments',
    tabContextKey: 'strategy.workspace.tabContext.experiments',
    match: (p) => p.startsWith('/strategy/experiments'),
    feature: 'strategy_experiment',
  },
  {
    key: 'marketRegime',
    path: '/strategy/market-regime',
    labelKey: 'strategy.workspace.tabs.marketRegime',
    tabContextKey: 'strategy.workspace.tabContext.marketRegime',
    match: (p) => p.startsWith('/strategy/market-regime'),
    feature: 'market_regime',
  },
  {
    key: 'assets',
    path: '/strategy/assets',
    labelKey: 'strategy.workspace.tabs.assets',
    tabContextKey: 'strategy.workspace.tabContext.assets',
    match: (p) => p.startsWith('/strategy/assets'),
    feature: 'strategy_asset',
  },
  {
    key: 'datasets',
    path: '/strategy/datasets',
    labelKey: 'strategy.workspace.tabs.datasets',
    tabContextKey: 'strategy.workspace.tabContext.datasets',
    match: (p) => p.startsWith('/strategy/datasets'),
    feature: null,
  },
  {
    key: 'factors',
    path: '/strategy/factors',
    labelKey: 'strategy.workspace.tabs.factors',
    tabContextKey: 'strategy.workspace.tabContext.factors',
    match: (p) => p.startsWith('/strategy/factors'),
    feature: null,
  },
  {
    key: 'models',
    path: '/strategy/models',
    labelKey: 'strategy.workspace.tabs.models',
    tabContextKey: 'strategy.workspace.tabContext.models',
    match: (p) => p.startsWith('/strategy/models'),
    feature: null,
  },
  {
    key: 'reports',
    path: '/strategy/reports',
    labelKey: 'strategy.workspace.tabs.reports',
    tabContextKey: 'strategy.workspace.tabContext.reports',
    match: (p) => p.startsWith('/strategy/reports'),
    feature: null,
  },
];

export default function StrategyShell() {
  const { t } = useTranslation();
  const location = useLocation();
  const navigate = useNavigate();
  const pathname = location.pathname;

  const isIdeRoute = useMemo(
    () => pathname === '/strategy/ide' || pathname.startsWith('/strategy/ide/'),
    [pathname],
  );

  const visibleTabs = useMemo(
    () =>
      TAB_DEFS.filter(
        (d) => d.feature === null || isFeatureEnabled(d.feature),
      ),
    [],
  );

  const activeKey = useMemo(() => {
    for (const d of TAB_DEFS) {
      if (d.feature !== null && !isFeatureEnabled(d.feature)) continue;
      if (d.match(pathname)) return d.key;
    }
    return visibleTabs[0]?.key ?? 'workspace';
  }, [pathname, visibleTabs]);

  const items = useMemo(
    () =>
      visibleTabs.map((d) => ({
        key: d.key,
        label: t(d.labelKey),
      })),
    [visibleTabs, t],
  );

  const activeDef = useMemo(
    () => TAB_DEFS.find((d) => d.key === activeKey) ?? TAB_DEFS[0],
    [activeKey],
  );

  const goTabPath = (key: string) => {
    const def = TAB_DEFS.find((d) => d.key === key);
    if (def && (def.feature === null || isFeatureEnabled(def.feature))) {
      navigate(def.path);
    }
  };

  const tabContextKey = useMemo(() => {
    if (pathname.startsWith('/strategy/workspace/template/')) {
      return 'strategy.workspace.tabContext.templateHub';
    }
    return activeDef.tabContextKey;
  }, [pathname, activeDef.tabContextKey]);

  if (isIdeRoute) {
    return (
      <ContentContainer>
        <Outlet />
      </ContentContainer>
    );
  }

  return (
    <ContentContainer>
      <Tabs
        activeKey={activeKey}
        items={items}
        onChange={goTabPath}
        onTabClick={(key) => goTabPath(key)}
        style={{ marginBottom: 8 }}
        tabBarStyle={{ marginBottom: 0 }}
      />
      <Paragraph type="secondary" style={{ marginBottom: 16, marginTop: 0 }}>
        {t(tabContextKey)}
      </Paragraph>
      <Outlet />
    </ContentContainer>
  );
}
