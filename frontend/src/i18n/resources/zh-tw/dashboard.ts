const dashboard = {
  dashboard: {
    welcome: '歡迎回來, {{name}}',
    subtitle: '外匯與 AI 量化工作台 — 檢視帳戶總覽與下方快速入口。',
    bindAccount: '綁定帳戶',
    accountOverview: '帳戶總覽',
    accountList: '帳戶列表',
    viewAll: '查看全部',
    noAccounts: '暫無帳戶，可先綁定交易帳戶再使用策略與排程。',
    emptyBindCta: '立即綁定帳戶',
    emptyWorkspaceCta: '先看策略工作台',
    emptyOverview: {
      message: '尚未綁定交易帳戶',
      description: '綁定後可檢視即時淨值與持倉並執行排程；未綁定時仍可瀏覽策略模板與 AI 能力。',
    },
    stats: {
      totalEquity: '總淨值',
      connected: '已連線',
      accountCount: '帳戶數',
      totalProfit: '總浮動盈虧',
    },
  fields: {
    balance: '餘額',
    equity: '淨值',
    floating: '浮動',
  },
  accountStatus: {
    disabled: '已停用',
    connected: '已連線',
    connecting: '連線中',
    disconnected: '未連線',
  },
  quickActions: {
    title: '快速操作',
    trading: '交易',
    market: '行情',
    accounts: '帳戶',
    analytics: '分析',
    bindAccount: '綁帳戶',
    closePosition: '平倉',
  },
  taskHub: {
    title: '我想…',
    subtitle: '依目標進入頁面（不必先記模組名；功能關閉時項目會自動隱藏）',
    go: '前往',
    cards: {
      createStrategy: { title: '建立一個策略', desc: '從模板開始，設定參數與綁定帳戶。' },
      aiWriteStrategy: { title: '用 AI 幫我寫策略', desc: '辯論、系統 AI 與 Agent 設定入口。' },
      backtestStrategy: { title: '回測既有策略', desc: '在模板頁選擇策略並發起回測驗證想法。' },
      runSchedule: { title: '上線一個策略排程', desc: '建立排程任務，將策略部署到執行環境。' },
      monitorRunning: { title: '檢視執行中的策略', desc: '在工作台總覽排程與健康狀態。' },
      analyzeLosses: { title: '分析為何虧損', desc: '匯總盈虧、勝率與回撤，掌握帳戶與策略表現。' },
    },
  },
  onboarding: {
    title: '新手任務',
    subtitle: '依序完成：連線帳戶 → 設定 AI → 策略與回測 → 實驗與排程（達成後卡片顯示「已完成」）。',
    done: '已完成',
    todo: '待完成',
    cta: '去完成',
    view: '檢視',
    aiSkip: '暫不設定 AI，跳過此項',
    cards: {
      connectAccount: {
        title: '連線交易帳戶',
        desc: '綁定 MT4/MT5 並為已連線狀態，供回測與排程使用。',
      },
      aiConfig: {
        title: '設定 AI 能力',
        desc: '在系統 AI 設定模型與金鑰，或在 Agent 頁綁定模型；亦可先跳過。',
      },
      createStrategy: {
        title: '建立策略',
        desc: '從策略模板建立草稿或儲存自己的版本。',
      },
      runBacktest: {
        title: '執行回測',
        desc: '在模板頁至少完成一次成功的回測執行。',
      },
      optimizeExperiment: {
        title: '參數實驗',
        desc: '建立並至少留下一筆策略參數實驗紀錄。',
      },
      startSchedule: {
        title: '建立排程',
        desc: '建立策略排程（預設不會自動啟用實盤，可於排程頁再開啟）。',
      },
    },
  },
  },
} as const;

export default dashboard;
