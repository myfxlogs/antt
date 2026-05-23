const product = {
  product: {
    compliance: {
      title: '风险提示',
      oneLiner: '历史表现不代表未来结果，也不构成任何收益保证。',
      body:
        '历史回测、评分、市场状态（Regime）标签与 AI 建议均不构成收益承诺；过往表现不代表未来结果。实盘交易需您本人确认并通过后端的统一风控门禁。',
    },
    ai: {
      notAdviceShort:
        'AI 仅提供建议与辅助，不保证结果；发布模板、启用调度与下单仍需您确认并满足风控与合规要求。',
    },
    mcp: {
      diagnosticPanel: '技术映射（诊断用）',
      diagnosticHint: '下列服务/RPC 名称仅供排障与研发对照，不作为面向交易员的主文案。',
    },
    diagnostic: {
      runIdLabel: '运行编号（内部参考）',
      supportNote: '说明',
      hint: '联系支持时可提供此编号；它不代表交易指令。',
    },
    empty: {
      bindAccountTitle: '先绑定账户，解锁完整工作台',
      bindAccountDesc: '绑定 MT 账户后，可使用策略、回测、参数实验与调度等能力。',
    },
  },
} as const;

export default product;
