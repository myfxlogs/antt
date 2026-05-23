const indicatorComposer = {
  indicatorComposer: {
    pageTitle: '指标编辑器',
    pageSubtitle: '编写 DSL 表达式、验证并创建可用指标包',
    playbook: {
      title: '本页做什么',
      body: '使用指标 DSL 编写复合指标表达式；验证通过后可创建为指标包，供策略实验与回测调用。关闭后按浏览器本地记录不再展示本提示。',
    },
    actions: {
      loadExample: '加载示例',
      validate: '验证 DSL',
      create: '创建指标包',
      refresh: '刷新',
    },
    errors: {
      invalidJSON: 'DSL 不是有效的 JSON',
      validateFailed: '验证 DSL 失败',
      nameRequired: '请输入指标包名称',
    },
    messages: {
      createSuccess: '指标包创建成功',
      createFailed: '创建指标包失败',
      evalSuccess: '指标评估完成',
      evalFailed: '指标评估失败',
    },
    editor: {
      help: '在下方编辑器中编写指标 DSL（JSON 格式），点击「验证 DSL」检查语法。',
    },
    validate: {
      valid: 'DSL 验证通过',
      invalid: 'DSL 验证未通过',
    },
    cards: {
      editor: 'DSL 编辑器',
      testRun: '评估测试',
      myPackages: '我的指标包',
    },
    create: {
      title: '创建指标包',
      namePlaceholder: '指标包名称',
      descPlaceholder: '描述（可选）',
      visibilityPrivate: '私有',
      visibilityPublic: '公开',
      submit: '创建',
      cancel: '取消',
    },
    eval: {
      form: {
        package: '指标包',
        packagePlaceholder: '选择指标包',
        account: '交易账户',
        symbol: '品种',
        timeframe: '周期',
        count: 'K 线数量',
      },
      columns: { key: '指标', value: '取值' },
      actions: { run: '开始评估' },
    },
    table: {
      name: '名称',
      version: '版本',
      outputs: '输出指标',
      status: '状态',
      visibility: '可见性',
      createdAt: '创建时间',
    },
  },
} as const;

export default indicatorComposer;
