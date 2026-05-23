const indicatorComposer = {
  indicatorComposer: {
    pageTitle: '指標編輯器',
    pageSubtitle: '編寫 DSL 表達式、驗證並建立可重用的指標包',
    playbook: {
      title: '本頁做什麼',
      body: '使用指標 DSL 編寫複合指標表達式；驗證通過後可建立為指標包，供策略實驗與回測調用。關閉後按瀏覽器本地記錄不再展示本提示。',
    },
    actions: {
      loadExample: '載入範例',
      validate: '驗證 DSL',
      create: '建立指標包',
      refresh: '重新整理',
    },
    errors: {
      invalidJSON: 'DSL 不是有效的 JSON',
      validateFailed: '驗證 DSL 失敗',
      nameRequired: '請輸入指標包名稱',
    },
    messages: {
      createSuccess: '指標包建立成功',
      createFailed: '建立指標包失敗',
      evalSuccess: '指標評估完成',
      evalFailed: '指標評估失敗',
    },
    editor: {
      help: '在下方編輯器中編寫指標 DSL（JSON 格式），點擊「驗證 DSL」檢查語法。',
    },
    validate: {
      valid: 'DSL 驗證通過',
      invalid: 'DSL 驗證未通過',
    },
    cards: {
      editor: 'DSL 編輯器',
      testRun: '評估測試',
      myPackages: '我的指標包',
    },
    create: {
      title: '建立指標包',
      namePlaceholder: '指標包名稱',
      descPlaceholder: '描述（可選）',
      visibilityPrivate: '私有',
      visibilityPublic: '公開',
      submit: '建立',
      cancel: '取消',
    },
    eval: {
      form: {
        package: '指標包',
        packagePlaceholder: '選擇指標包',
        account: '交易帳戶',
        symbol: '品種',
        timeframe: '週期',
        count: 'K 線數量',
      },
      columns: { key: '指標', value: '取值' },
      actions: { run: '開始評估' },
    },
    table: {
      name: '名稱',
      version: '版本',
      outputs: '輸出指標',
      status: '狀態',
      visibility: '可見性',
      createdAt: '建立時間',
    },
  },
} as const;

export default indicatorComposer;
