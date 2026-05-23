/**
 * 路由页面组件注册表
 *
 * 将所有 lazy() 导入集中管理，避免 App.tsx 中 35+ 行重复的 lazy import。
 * 每处 lazy import 在 bundle 中产生独立 chunk 声明，这里不做拆分合并，
 * 仅做代码组织层面的集中。
 */
import { lazyPage } from '@/utils/lazyPage';

// ── 公共页面 ──
export const Login = lazyPage(() => import('@/pages/auth/Login'));
export const Register = lazyPage(() => import('@/pages/auth/Register'));

// ── 主布局页面 ──
export const Dashboard = lazyPage(() => import('@/pages/dashboard/Dashboard'));
export const AccountDetail = lazyPage(() => import('@/pages/accounts/AccountDetail'));
export const BindAccount = lazyPage(() => import('@/pages/accounts/BindAccount'));
export const Summary = lazyPage(() => import('@/pages/analytics/Summary'));
export const LogManagement = lazyPage(() => import('@/pages/logs/LogManagement'));

// ── AI 页面 ──
export const DebatePage = lazyPage(() => import('@/pages/ai/debate/DebatePageV2'));
export const SystemAI = lazyPage(() => import('@/pages/ai/SystemAI'));
export const AISettings = lazyPage(() => import('@/pages/ai/AISettings'));

// ── 策略页面 ──
export const StrategyIdePage = lazyPage(() => import('@/pages/strategy/StrategyIdePage'));
export const StrategyTemplatePage = lazyPage(() => import('@/pages/strategy/StrategyTemplatePage'));
export const StrategyExperimentPage = lazyPage(() => import('@/pages/strategy/StrategyExperimentPage'));
export const StrategyWorkspaceOverview = lazyPage(() => import('@/pages/strategy/StrategyWorkspaceOverview'));
export const StrategyTemplateAnchorPage = lazyPage(() => import('@/pages/strategy/StrategyTemplateAnchorPage'));
export const MarketRegimePage = lazyPage(() => import('@/pages/strategy/MarketRegimePage'));
export const MarketRegimeModelPage = lazyPage(() => import('@/pages/strategy/MarketRegimeModelPage'));
export const MarketRegimeIndicatorPage = lazyPage(() => import('@/pages/strategy/MarketRegimeIndicatorPage'));
export const IndicatorComposerPage = lazyPage(() => import('@/pages/strategy/IndicatorComposerPage'));
export const StrategyAssetPage = lazyPage(() => import('@/pages/strategy/StrategyAssetPage'));
export const StrategySchedulePage = lazyPage(() => import('@/pages/strategy/StrategySchedulePage'));
export const StrategyScheduleLogsPage = lazyPage(() => import('@/pages/strategy/StrategyScheduleLogsPage'));

// ── 管理页面 ──
export const AdminDashboard = lazyPage(() => import('@/pages/admin/Dashboard'));
export const UserManagement = lazyPage(() => import('@/pages/admin/UserManagement'));
export const AccountManagement = lazyPage(() => import('@/pages/admin/AccountManagement'));
export const TradingMonitor = lazyPage(() => import('@/pages/admin/TradingMonitor'));
export const OperationLogs = lazyPage(() => import('@/pages/admin/OperationLogs'));
export const SystemConfig = lazyPage(() => import('@/pages/admin/SystemConfig'));

// ── 量化研究板块 ──
export const DatasetsPage = lazyPage(() => import('@/pages/strategy/DatasetsPage'));
export const FactorsPage = lazyPage(() => import('@/pages/strategy/FactorsPage'));
export const ModelsPage = lazyPage(() => import('@/pages/strategy/ModelsPage'));
export const ReportsPage = lazyPage(() => import('@/pages/strategy/ReportsPage'));
export const ResearchShell = lazyPage(() => import('@/pages/strategy/ResearchShell'));
export const UniversesPage = lazyPage(() => import('@/pages/research/UniversesPage'));
export const HypothesesPage = lazyPage(() => import('@/pages/research/HypothesesPage'));
export const SignalsPage = lazyPage(() => import('@/pages/research/SignalsPage'));
export const FeatureSetsPage = lazyPage(() => import('@/pages/research/FeatureSetsPage'));
export const ExperimentsPage = lazyPage(() => import('@/pages/research/ExperimentsPage'));
export const GovernancePage = lazyPage(() => import('@/pages/research/GovernancePage'));
export const LineagePage = lazyPage(() => import('@/pages/research/LineagePage'));
export const CatalogPage = lazyPage(() => import('@/pages/research/CatalogPage'));
export const PaperTradingPage = lazyPage(() => import('@/pages/research/PaperTradingPage'));
export const NotebookPage = lazyPage(() => import('@/pages/research/NotebookPage'));
export const WorkspacesPage = lazyPage(() => import('@/pages/research/WorkspacesPage'));

