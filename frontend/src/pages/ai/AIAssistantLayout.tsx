import { useEffect, useMemo } from 'react';
import { Tabs } from 'antd';
import { Outlet, useLocation, useNavigate } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import { useAgentStore } from './agentStore';

function resolveAiAssistantTabKey(pathname: string): string {
	const p = pathname || '';
	if (p.startsWith('/ai/debate')) return '/ai/debate';
	if (p.startsWith('/ai/agents')) return '/ai/agents';
	if (p.startsWith('/ai/settings')) return '/ai/settings';
	return '/ai/debate';
}

export default function AIAssistantLayout() {
	const { t } = useTranslation();
	const location = useLocation();
	const navigate = useNavigate();
	const preloadAgents = useAgentStore((s) => s.preload);

	// 进入任意 /ai/* 时预加载 Agent 定义；禁用的子路由由 App.tsx 中 Navigate 统一重定向。
	useEffect(() => {
		void preloadAgents();
	}, [preloadAgents]);

	const tabItems = useMemo(
		() => [
			{ key: '/ai/debate', label: t('ai.tabs.debate', { defaultValue: t('ai.debate.title') }) },
			{ key: '/ai/settings', label: t('ai.tabs.settings', { defaultValue: t('ai.settings.pageTitle') }) },
			{ key: '/ai/agents', label: t('ai.tabs.agentSettings', { defaultValue: t('ai.settings.agent.title') }) },
		],
		[t],
	);

	const activeKey = useMemo(() => resolveAiAssistantTabKey(location.pathname), [location.pathname]);

	return (
		<div className="ai-assistant-scope">
			<Tabs
				activeKey={activeKey}
				items={tabItems}
				onChange={(key) => navigate(key)}
			/>
			<Outlet />
		</div>
	);
}
