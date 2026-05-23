/**
 * Research module i18n resources.
 *
 * Structure mirrors the sub-domain breakdown:
 *   - Dataset, Factor, Signal, Model, Report, Hypothesis,
 *     Universe, Lineage, Robustness, PaperTrading, Task, FeatureSet
 *
 * For now each sub-domain is a lightweight stub; real translations
 * will be merged from individual files (e.g., ./research_dataset).
 */

const researchEn = {
  research: {
    shell: {
      title: 'Research IDE',
      searchPlaceholder: 'Search symbols, factors, reports...',
      sidebarHeader: 'Research Explorer',
      inspectorHeader: 'Inspector',
      tasksHeader: 'Tasks',
      noTasks: 'No active tasks.',
      collapseSidebar: 'Collapse sidebar',
      expandSidebar: 'Expand sidebar',
    },
    context: {
      accountLabel: 'Account',
      symbolLabel: 'Symbol',
      timeframeLabel: 'Timeframe',
    },
    tree: {
      datasets: 'Datasets',
      factors: 'Factors',
      signals: 'Signals',
      models: 'Models',
      reports: 'Reports',
      hypotheses: 'Hypotheses',
    },
    workbench: {
      overview: 'Overview',
      editor: 'Editor',
      backtest: 'Backtest',
      chart: 'Chart',
      logs: 'Logs',
    },
    placeholder: {
      datasets: 'Datasets — Coming soon',
      factors: 'Factors — Coming soon',
      models: 'Models — Coming soon',
      reports: 'Reports — Coming soon',
    },
  },
} as const;

const researchZhCN = {
  research: {
    shell: {
      title: '研究IDE',
      searchPlaceholder: '搜索品种、因子、报告...',
      sidebarHeader: '研究资源管理器',
      inspectorHeader: '检查器',
      tasksHeader: '任务',
      noTasks: '无活动任务。',
      collapseSidebar: '折叠侧边栏',
      expandSidebar: '展开侧边栏',
    },
    context: {
      accountLabel: '账户',
      symbolLabel: '品种',
      timeframeLabel: '时间周期',
    },
    tree: {
      datasets: '数据集',
      factors: '因子',
      signals: '信号',
      models: '模型',
      reports: '报告',
      hypotheses: '假设',
    },
    workbench: {
      overview: '总览',
      editor: '编辑器',
      backtest: '回测',
      chart: '图表',
      logs: '日志',
    },
    placeholder: {
      datasets: '数据集 — 即将推出',
      factors: '因子 — 即将推出',
      models: '模型 — 即将推出',
      reports: '报告 — 即将推出',
    },
  },
} as const;

export { researchEn, researchZhCN };
