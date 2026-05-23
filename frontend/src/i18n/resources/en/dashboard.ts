const dashboard = {
  dashboard: {
    welcome: 'Welcome back, {{name}}',
    subtitle: 'FX & AI quant workbench — account overview and quick actions below.',
    bindAccount: 'Bind Account',
    accountOverview: 'Account Overview',
    accountList: 'Account List',
    viewAll: 'View all',
    noAccounts: 'No accounts yet. Bind a trading account to unlock strategy and scheduling flows.',
    emptyBindCta: 'Bind account now',
    emptyWorkspaceCta: 'Open strategy workspace',
    emptyOverview: {
      message: 'No trading account linked yet',
      description: 'After binding you will see live equity and can run schedules; you can still explore templates and AI.',
    },
    stats: {
      totalEquity: 'Total Equity',
      connected: 'Connected',
      accountCount: 'Accounts',
      totalProfit: 'Total Floating P/L',
    },
  fields: {
    balance: 'Balance',
    equity: 'Equity',
    floating: 'Floating P/L',
  },
  accountStatus: {
    disabled: 'Disabled',
    connected: 'Connected',
    connecting: 'Connecting',
    disconnected: 'Disconnected',
  },
  quickActions: {
    title: 'Quick Actions',
    trading: 'Trading',
    market: 'Market',
    accounts: 'Accounts',
    analytics: 'Analytics',
    bindAccount: 'Bind',
    closePosition: 'Close',
  },
  taskHub: {
    title: 'I want to…',
    subtitle: 'Pick a goal—no need to memorize module names (items hide when disabled via feature flags)',
    go: 'Go',
    cards: {
      createStrategy: { title: 'Create a strategy', desc: 'Start from a template, tune parameters, and bind accounts.' },
      aiWriteStrategy: { title: 'Use AI to help write a strategy', desc: 'Debate, system AI, and agent configuration.' },
      backtestStrategy: { title: 'Backtest an existing strategy', desc: 'Open templates, pick a strategy, and run a backtest.' },
      runSchedule: { title: 'Ship a strategy schedule', desc: 'Create cron schedules and deploy to your environment.' },
      monitorRunning: { title: 'See what is running', desc: 'Workspace overview of schedules and health.' },
      analyzeLosses: { title: 'Understand drawdowns', desc: 'PnL, win rate, and drawdown summaries across accounts.' },
    },
  },
  onboarding: {
    title: 'Getting started',
    subtitle: 'Complete in order: account → AI → strategy & backtest → experiments & schedules. Cards show Done when criteria are met.',
    done: 'Done',
    todo: 'To do',
    cta: 'Continue',
    view: 'Open',
    aiSkip: 'Skip AI setup for now',
    cards: {
      connectAccount: {
        title: 'Connect a trading account',
        desc: 'Bind MT4/MT5 and reach Connected status for backtests and schedules.',
      },
      aiConfig: {
        title: 'Configure AI',
        desc: 'Set provider keys and models under System AI, or bind models for agents; you can skip if not needed.',
      },
      createStrategy: {
        title: 'Create a strategy',
        desc: 'Save a draft or your own template from the strategy templates page.',
      },
      runBacktest: {
        title: 'Run a backtest',
        desc: 'Complete at least one successful backtest run from the templates page.',
      },
      optimizeExperiment: {
        title: 'Parameter experiment',
        desc: 'Create at least one strategy experiment (including in-progress).',
      },
      startSchedule: {
        title: 'Create a schedule',
        desc: 'Create a strategy schedule (live trading stays off until you enable it).',
      },
    },
  },
  },
} as const;

export default dashboard;
