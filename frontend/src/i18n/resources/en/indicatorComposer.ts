const indicatorComposer = {
  indicatorComposer: {
    pageTitle: 'Indicator Composer',
    pageSubtitle: 'Write DSL expressions, validate and create reusable indicator packages',
    playbook: {
      title: 'What does this page do',
      body: 'Use indicator DSL to compose complex indicator expressions. After validation, create indicator packages for strategy experiments and backtests. Closing hides this tip (stored in browser local storage).',
    },
    actions: {
      loadExample: 'Load Example',
      validate: 'Validate DSL',
      create: 'Create Package',
      refresh: 'Refresh',
    },
    errors: {
      invalidJSON: 'DSL is not valid JSON',
      validateFailed: 'DSL validation failed',
      nameRequired: 'Package name is required',
    },
    messages: {
      createSuccess: 'Package created successfully',
      createFailed: 'Failed to create package',
      evalSuccess: 'Evaluation completed',
      evalFailed: 'Evaluation failed',
    },
    editor: {
      help: 'Edit your indicator DSL (JSON format) below, then click "Validate DSL" to check syntax.',
    },
    validate: {
      valid: 'DSL is valid',
      invalid: 'DSL is invalid',
    },
    cards: {
      editor: 'DSL Editor',
      testRun: 'Evaluation',
      myPackages: 'My Packages',
    },
    create: {
      title: 'Create Package',
      namePlaceholder: 'Package name',
      descPlaceholder: 'Description (optional)',
      visibilityPrivate: 'Private',
      visibilityPublic: 'Public',
      submit: 'Create',
      cancel: 'Cancel',
    },
    eval: {
      form: {
        package: 'Package',
        packagePlaceholder: 'Select a package',
        account: 'Account',
        symbol: 'Symbol',
        timeframe: 'Timeframe',
        count: 'Bar Count',
      },
      columns: { key: 'Indicator', value: 'Value' },
      actions: { run: 'Run Evaluation' },
    },
    table: {
      name: 'Name',
      version: 'Version',
      outputs: 'Outputs',
      status: 'Status',
      visibility: 'Visibility',
      createdAt: 'Created At',
    },
  },
} as const;

export default indicatorComposer;
