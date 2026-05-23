const logs = {
  logs: {
    success: 'Success',
    failed: 'Failed',
    time: 'Time',
    eventType: 'Event type',
    status: 'Status',
    server: 'Server',
    loginId: 'Login ID',
    message: 'Message',
    duration: 'Duration',
    product: 'Product',
    period: 'Period',
    signal: 'Signal',
    signalPrice: 'Signal price',
    executionPrice: 'Execution price',
    profit: 'P/L',
    cost: 'Cost',
    error: 'Error',
    module: 'Module',
    action: 'Action',
    details: 'Details',
    ip: 'IP',

    connectionLogs: 'Connection logs',
    executionLogs: 'Execution logs',
    orderHistory: 'Order history',
    operationLogs: 'Operation logs',

    dateRange: 'Date range',
    symbol: 'Symbol',
    exampleSymbolPlaceholder: 'e.g. EURUSD',
    accountId: 'Account ID',

    search: 'Search',
    reset: 'Reset',
    orderTable: {
      ticket: 'Ticket',
      type: 'Type',
      lots: 'Lots',
      open: 'Open',
      close: 'Close',
    },
    empty: {
      noData: 'No log rows for the current filters',
      noMatch: 'No rows match the extra filters; try clearing them',
      ctaBind: 'Bind an account',
      ctaReset: 'Reset filters and refresh',
    },
  },
} as const;

export default logs;
