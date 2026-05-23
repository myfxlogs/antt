const product = {
  product: {
    compliance: {
      title: 'Risk notice',
      oneLiner: 'Past performance does not guarantee future results.',
      body:
        'Past performance, backtests, scores, regime labels and AI suggestions are not guarantees of future results. Live trading requires your confirmation and backend risk checks.',
    },
    ai: {
      notAdviceShort: 'AI output is suggestive only—not a guarantee. Publishing, schedules and live orders still require your confirmation and risk gates.',
    },
    mcp: {
      diagnosticPanel: 'Technical mapping (diagnostics)',
      diagnosticHint: 'Service and RPC names are for troubleshooting only—not primary user concepts.',
    },
    diagnostic: {
      runIdLabel: 'Run reference',
      supportNote: 'How to use this',
      hint: 'For support: share this reference. It is not a trading instruction.',
    },
    empty: {
      bindAccountTitle: 'Connect an account to unlock the workspace',
      bindAccountDesc: 'Bind your MT account first, then strategies, backtests, experiments and schedules become available.',
    },
  },
} as const;

export default product;
