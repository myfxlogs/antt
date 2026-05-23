const dashboard = {
  dashboard: {
    welcome: '欢迎回来, {{name}}',
    subtitle: '外汇与 AI 量化工作台 — 查看账户总览与下方快速入口。',
    bindAccount: '绑定账户',
    accountOverview: '账户总览',
    accountList: '账户列表',
    viewAll: '查看全部',
    noAccounts: '暂无账户，可先绑定交易账户再使用策略与调度能力。',
    emptyBindCta: '立即绑定账户',
    emptyWorkspaceCta: '先看策略工作台',
    emptyOverview: {
      message: '尚未绑定交易账户',
      description: '绑定后可查看实时净值与持仓并运行调度；未绑定时仍可浏览策略模板与 AI 能力。',
    },
    stats: {
      totalEquity: '总净值',
      connected: '已连接',
      accountCount: '账户数',
      totalProfit: '总浮动盈亏',
    },
  fields: {
    balance: '余额',
    equity: '净值',
    floating: '浮动',
  },
  accountStatus: {
    disabled: '已禁用',
    connected: '已连接',
    connecting: '连接中',
    disconnected: '未连接',
  },
  quickActions: {
    title: '快速操作',
    trading: '交易',
    market: '行情',
    accounts: '账户',
    analytics: '分析',
    bindAccount: '绑账户',
    closePosition: '平仓',
  },
  taskHub: {
    title: '我想…',
    subtitle: '按目标进入页面（不必先记住模块名；受功能开关影响时条目会自动隐藏）',
    go: '前往',
    cards: {
      createStrategy: { title: '创建一个策略', desc: '从模板开始，配置参数与绑定账户。' },
      aiWriteStrategy: { title: '用 AI 帮我写策略', desc: '辩论、系统 AI 与智能体配置入口。' },
      backtestStrategy: { title: '回测已有策略', desc: '在模板页选择策略并发起回测验证思路。' },
      runSchedule: { title: '上线一个策略调度', desc: '创建定时任务，把策略部署到运行环境。' },
      monitorRunning: { title: '查看正在运行的策略', desc: '在工作台总览调度与健康状态。' },
      analyzeLosses: { title: '分析为什么亏损', desc: '汇总盈亏、胜率与回撤，定位账户与策略表现。' },
    },
  },
  onboarding: {
    title: '新手任务',
    subtitle: '按顺序完成：连接账户 → 配置 AI → 策略与回测 → 实验与调度（完成后卡片会显示「已完成」）。',
    done: '已完成',
    todo: '待完成',
    cta: '去完成',
    view: '查看',
    aiSkip: '暂不配置 AI，跳过此项',
    cards: {
      connectAccount: {
        title: '连接交易账户',
        desc: '绑定 MT4/MT5 账户并处于已连接状态，用于回测与调度。',
      },
      aiConfig: {
        title: '配置 AI 能力',
        desc: '在系统 AI 中配置模型与密钥，或在智能体页为 Agent 绑定模型；也可先跳过。',
      },
      createStrategy: {
        title: '创建策略',
        desc: '从策略模板创建草稿或保存自己的策略版本。',
      },
      runBacktest: {
        title: '运行回测',
        desc: '在模板页发起至少一次成功的回测运行。',
      },
      optimizeExperiment: {
        title: '参数实验',
        desc: '创建并完成至少一次策略参数实验（含进行中记录）。',
      },
      startSchedule: {
        title: '创建调度',
        desc: '创建策略调度（默认不自动启用实盘，可在调度页再开启）。',
      },
    },
  },
  },
} as const;

export default dashboard;
