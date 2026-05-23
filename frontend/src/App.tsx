import { BrowserRouter, Routes, Route, Navigate, Outlet } from 'react-router-dom';
import { ConfigProvider, Spin } from 'antd';
import zhCN from 'antd/locale/zh_CN';
import zhTW from 'antd/locale/zh_TW';
import enUS from 'antd/locale/en_US';
import jaJP from 'antd/locale/ja_JP';
import viVN from 'antd/locale/vi_VN';
import dayjs from 'dayjs';
import 'dayjs/locale/zh-cn';
import 'dayjs/locale/zh-tw';
import 'dayjs/locale/ja';
import 'dayjs/locale/vi';
import { useEffect, useState } from 'react';

import { useAuthStore } from '@/stores/authStore';
import { ConnectProvider } from '@/providers/ConnectProvider';
import i18n, { normalizeLanguage, type SupportedLanguage } from '@/i18n';
import MainLayout from '@/components/layout/MainLayout';
import AdminLayout from '@/components/layout/AdminLayout';
import RequireFeature, { RequireStrategyHub } from '@/components/auth/RequireFeature';
import StrategyShell from '@/pages/strategy/StrategyShell';
import StrategyTemplateIdRedirect from '@/pages/strategy/StrategyTemplateIdRedirect';
import { isFeatureEnabled } from '@/config/features';
import AIAssistantLayout from '@/pages/ai/AIAssistantLayout';
import RequireAIConfig from '@/pages/ai/components/RequireAIConfig';
import LazyRoute, { FULL_PAGE_FALLBACK } from '@/components/common/LazyRoute';
import {
  Login, Register,
  Dashboard, AccountDetail, BindAccount, Summary, LogManagement,
  DebatePage, SystemAI, AISettings,
  StrategyIdePage, StrategyTemplatePage, StrategyExperimentPage,
  StrategyWorkspaceOverview, StrategyTemplateAnchorPage,
  MarketRegimePage, MarketRegimeModelPage, MarketRegimeIndicatorPage,
  IndicatorComposerPage, StrategyAssetPage,
  StrategySchedulePage, StrategyScheduleLogsPage,
  DatasetsPage, FactorsPage, ModelsPage, ReportsPage, ResearchShell,
  UniversesPage, HypothesesPage, SignalsPage, FeatureSetsPage,
  ExperimentsPage, GovernancePage, LineagePage, CatalogPage, PaperTradingPage, NotebookPage, WorkspacesPage,
  AdminDashboard, UserManagement, AccountManagement,
  TradingMonitor, OperationLogs, SystemConfig,
} from '@/config/routes';

// ── 国际化映射 ──
const LOCALE_MAP: Record<string, { antd: typeof zhCN; dayjs: string }> = {
  'zh-cn': { antd: zhCN, dayjs: 'zh-cn' },
  'zh-tw': { antd: zhTW, dayjs: 'zh-tw' },
  ja: { antd: jaJP, dayjs: 'ja' },
  vi: { antd: viVN, dayjs: 'vi' },
};
const DEFAULT_LOCALE = { antd: enUS, dayjs: 'en' } as const;

function resolveLocale(lang: string) {
  return LOCALE_MAP[lang] ?? DEFAULT_LOCALE;
}

// ── 路由守卫 ──

function AuthGate({ children }: { children: React.ReactNode }) {
  const { _hasHydrated } = useAuthStore();
  if (!_hasHydrated) {
    return <div className="min-h-screen flex items-center justify-center"><Spin size="large" /></div>;
  }
  return <>{children}</>;
}

function ProtectedRoute() {
  const { isAuthenticated } = useAuthStore();
  return isAuthenticated ? <Outlet /> : <Navigate to="/login" replace />;
}

function GuestGuard({ children }: { children: React.ReactNode }) {
  const { isAuthenticated } = useAuthStore();
  return isAuthenticated ? <Navigate to="/" replace /> : <>{children}</>;
}

function AdminGuard({ children }: { children: React.ReactNode }) {
  const { isAuthenticated, user } = useAuthStore();
  const adminRoles = ['super_admin', 'operation', 'customer_service', 'audit'];
  if (!isAuthenticated) return <Navigate to="/login" replace />;
  if (!user?.role || !adminRoles.includes(user.role)) return <Navigate to="/" replace />;
  return <>{children}</>;
}

function AIAssistantIndexRedirect() {
  return <Navigate to={isFeatureEnabled('debate_v2') ? '/ai/debate' : '/ai/settings'} replace />;
}

// ── 功能路由包裹组件 ──

/** 带 feature flag 控制的延迟路由 */
function FeatureLazyRoute({ feature, component }: { feature: string; component: React.ComponentType }) {
  return (
    <RequireFeature feature={feature}>
      <LazyRoute component={component} />
    </RequireFeature>
  );
}

export default function App() {
  const [lang, setLang] = useState<SupportedLanguage>(normalizeLanguage(i18n.language));

  useEffect(() => {
    const handler = (lng: string) => setLang(normalizeLanguage(lng));
    i18n.on('languageChanged', handler);
    return () => { i18n.off('languageChanged', handler); };
  }, []);

  useEffect(() => {
    dayjs.locale(resolveLocale(lang).dayjs);
  }, [lang]);

  return (
    <ConfigProvider locale={resolveLocale(lang).antd}>
      <BrowserRouter>
        <ConnectProvider>
          <AuthGate>
            <Routes>
              {/* ── 公共路由 ── */}
              <Route path="/login" element={<GuestGuard><LazyRoute component={Login} fallback={FULL_PAGE_FALLBACK} /></GuestGuard>} />
              <Route path="/register" element={<GuestGuard><LazyRoute component={Register} fallback={FULL_PAGE_FALLBACK} /></GuestGuard>} />

              {/* ── 受保护路由 ── */}
              <Route element={<ProtectedRoute />}>
              {/* ── 主布局路由 ── */}
              <Route path="/" element={<MainLayout />}>
                <Route index element={<LazyRoute component={Dashboard} />} />
                <Route path="accounts/:id" element={<LazyRoute component={AccountDetail} />} />
                <Route path="accounts/bind" element={<LazyRoute component={BindAccount} />} />
                <Route path="analytics" element={<FeatureLazyRoute feature="analytics" component={Summary} />} />

                {/* AI 子路由 */}
                <Route path="ai" element={<RequireFeature feature="ai"><AIAssistantLayout /></RequireFeature>}>
                  <Route index element={<AIAssistantIndexRedirect />} />
                  <Route path="debate" element={
                    <RequireFeature feature="debate_v2">
                      <RequireAIConfig><LazyRoute component={DebatePage} /></RequireAIConfig>
                    </RequireFeature>
                  } />
                  <Route path="settings" element={<LazyRoute component={SystemAI} />} />
                  <Route path="agents" element={<LazyRoute component={AISettings} />} />
                  <Route path="agent-tokens" element={<Navigate to="/ai/settings" replace />} />
                  <Route path="mcp-tools" element={<Navigate to="/ai/settings" replace />} />
                  <Route path="agent-audit" element={<Navigate to="/ai/settings" replace />} />
                </Route>

                {/* 策略子路由 */}
                <Route path="strategy" element={
                  <RequireStrategyHub><LazyRoute component={StrategyShell} /></RequireStrategyHub>
                }>
                  <Route index element={<Navigate to="workspace" replace />} />
                  <Route path="ide/:templateId" element={<FeatureLazyRoute feature="strategy" component={StrategyIdePage} />} />
                  <Route path="ide" element={<FeatureLazyRoute feature="strategy" component={StrategyIdePage} />} />
                  <Route path="workspace" element={<LazyRoute component={StrategyWorkspaceOverview} />} />
                  <Route path="workspace/template/:templateId" element={<FeatureLazyRoute feature="strategy" component={StrategyTemplateAnchorPage} />} />
                  <Route path="templates/:templateId" element={<StrategyTemplateIdRedirect />} />
                  <Route path="templates" element={<FeatureLazyRoute feature="strategy" component={StrategyTemplatePage} />} />
                  <Route path="experiments" element={<FeatureLazyRoute feature="strategy_experiment" component={StrategyExperimentPage} />} />
                  <Route path="market-regime/models" element={<FeatureLazyRoute feature="market_regime" component={MarketRegimeModelPage} />} />
                  <Route path="market-regime/indicators" element={<FeatureLazyRoute feature="market_regime" component={MarketRegimeIndicatorPage} />} />
                  <Route path="market-regime/indicators/composer" element={<FeatureLazyRoute feature="market_regime" component={IndicatorComposerPage} />} />
                  <Route path="market-regime" element={<FeatureLazyRoute feature="market_regime" component={MarketRegimePage} />} />
                  <Route path="assets" element={<FeatureLazyRoute feature="strategy_asset" component={StrategyAssetPage} />} />
                  <Route path="schedules" element={<FeatureLazyRoute feature="strategy" component={StrategySchedulePage} />} />
                  <Route path="schedules/:id/logs" element={<FeatureLazyRoute feature="strategy" component={StrategyScheduleLogsPage} />} />
                  <Route path="datasets" element={<LazyRoute component={DatasetsPage} />} />
                  <Route path="factors" element={<LazyRoute component={FactorsPage} />} />
                  <Route path="models" element={<LazyRoute component={ModelsPage} />} />
                  <Route path="reports" element={<LazyRoute component={ReportsPage} />} />
                  <Route path="universes" element={<LazyRoute component={UniversesPage} />} />
                  <Route path="hypotheses" element={<LazyRoute component={HypothesesPage} />} />
                  <Route path="signals" element={<LazyRoute component={SignalsPage} />} />
                  <Route path="feature-sets" element={<LazyRoute component={FeatureSetsPage} />} />
                  <Route path="experiments" element={<LazyRoute component={ExperimentsPage} />} />
                  <Route path="governance" element={<LazyRoute component={GovernancePage} />} />
                  <Route path="lineage" element={<LazyRoute component={LineagePage} />} />
                  <Route path="catalog" element={<LazyRoute component={CatalogPage} />} />
                  <Route path="paper-trading" element={<LazyRoute component={PaperTradingPage} />} />
                  <Route path="notebook" element={<LazyRoute component={NotebookPage} />} />
                  <Route path="workspaces" element={<LazyRoute component={WorkspacesPage} />} />
                </Route>

                <Route path="logs" element={<FeatureLazyRoute feature="log" component={LogManagement} />} />

                {/* Research 量化研究 */}
                <Route path="research" element={<LazyRoute component={ResearchShell} />}>
                  <Route index element={<LazyRoute component={DatasetsPage} />} />
                  <Route path="datasets" element={<LazyRoute component={DatasetsPage} />} />
                  <Route path="factors" element={<LazyRoute component={FactorsPage} />} />
                  <Route path="models" element={<LazyRoute component={ModelsPage} />} />
                  <Route path="reports" element={<LazyRoute component={ReportsPage} />} />
                  <Route path="universes" element={<LazyRoute component={UniversesPage} />} />
                  <Route path="hypotheses" element={<LazyRoute component={HypothesesPage} />} />
                  <Route path="signals" element={<LazyRoute component={SignalsPage} />} />
                  <Route path="feature-sets" element={<LazyRoute component={FeatureSetsPage} />} />
                  <Route path="experiments" element={<LazyRoute component={ExperimentsPage} />} />
                  <Route path="governance" element={<LazyRoute component={GovernancePage} />} />
                  <Route path="lineage" element={<LazyRoute component={LineagePage} />} />
                  <Route path="catalog" element={<LazyRoute component={CatalogPage} />} />
                  <Route path="paper-trading" element={<LazyRoute component={PaperTradingPage} />} />
                  <Route path="notebook" element={<LazyRoute component={NotebookPage} />} />
                  <Route path="workspaces" element={<LazyRoute component={WorkspacesPage} />} />
                </Route>
              </Route>

              {/* ── 管理路由 ── */}
              <Route path="/admin" element={<AdminGuard><AdminLayout /></AdminGuard>}>
                <Route index element={<LazyRoute component={AdminDashboard} />} />
                <Route path="users" element={<LazyRoute component={UserManagement} />} />
                <Route path="accounts" element={<LazyRoute component={AccountManagement} />} />
                <Route path="trading" element={<LazyRoute component={TradingMonitor} />} />
                <Route path="logs" element={<LazyRoute component={OperationLogs} />} />
                <Route path="config" element={<LazyRoute component={SystemConfig} />} />
              </Route>
              </Route>{/* ProtectedRoute end */}

              <Route path="*" element={<Navigate to="/" replace />} />
            </Routes>
          </AuthGate>
        </ConnectProvider>
      </BrowserRouter>
    </ConfigProvider>
  );
}
