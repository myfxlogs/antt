const product = {
  product: {
    compliance: {
      title: '風險提示',
      oneLiner: '過去績效不代表未來結果，亦不構成收益保證。',
      body:
        '歷史回測、評分、市場狀態（Regime）標籤與 AI 建議均不構成收益承諾；過往表現不代表未來結果。實盤交易需您本人確認並通過後端統一風控。',
    },
    ai: {
      notAdviceShort: 'AI 僅提供建議與輔助，不保證結果；發布、排程與下單仍需您確認並符合風控。',
    },
    mcp: {
      diagnosticPanel: '技術對照（診斷用）',
      diagnosticHint: '服務/RPC 名稱僅供排障，不作為主要使用者文案。',
    },
    diagnostic: {
      runIdLabel: '執行編號（內部參考）',
      supportNote: '說明',
      hint: '聯絡支援可提供此編號；不代表交易指令。',
    },
    empty: {
      bindAccountTitle: '先綁定帳戶，解鎖完整工作台',
      bindAccountDesc: '綁定 MT 帳戶後，可使用策略、回測、實驗與排程等能力。',
    },
  },
} as const;

export default product;
