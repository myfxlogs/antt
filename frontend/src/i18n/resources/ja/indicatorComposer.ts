const indicatorComposer = {
  indicatorComposer: {
    pageTitle: '指標エディタ',
    pageSubtitle: 'DSL式を作成・検証し、再利用可能な指標パッケージを作成します',
    playbook: {
      title: 'このページの使い方',
      body: '指標DSLを使用して複合指標式を作成します。検証後、戦略実験やバックテスト用の指標パッケージを作成できます。閉じるとヒントは非表示になります（ブラウザのローカルストレージに保存）。',
    },
    actions: {
      loadExample: 'サンプルを読み込む',
      validate: 'DSLを検証',
      create: 'パッケージを作成',
      refresh: '更新',
    },
    errors: {
      invalidJSON: 'DSLが有効なJSONではありません',
      validateFailed: 'DSL検証に失敗しました',
      nameRequired: 'パッケージ名を入力してください',
    },
    messages: {
      createSuccess: 'パッケージが作成されました',
      createFailed: 'パッケージの作成に失敗しました',
      evalSuccess: '評価が完了しました',
      evalFailed: '評価に失敗しました',
    },
    editor: {
      help: '下のエディタで指標DSL（JSON形式）を編集し、「DSLを検証」をクリックして構文をチェックします。',
    },
    validate: {
      valid: 'DSLは有効です',
      invalid: 'DSLは無効です',
    },
    cards: {
      editor: 'DSLエディタ',
      testRun: '評価テスト',
      myPackages: 'マイパッケージ',
    },
    create: {
      title: 'パッケージを作成',
      namePlaceholder: 'パッケージ名',
      descPlaceholder: '説明（任意）',
      visibilityPrivate: '非公開',
      visibilityPublic: '公開',
      submit: '作成',
      cancel: 'キャンセル',
    },
    eval: {
      form: {
        package: 'パッケージ',
        packagePlaceholder: 'パッケージを選択',
        account: '取引口座',
        symbol: '銘柄',
        timeframe: '時間足',
        count: 'バー数',
      },
      columns: { key: '指標', value: '値' },
      actions: { run: '評価を実行' },
    },
    table: {
      name: '名前',
      version: 'バージョン',
      outputs: '出力指標',
      status: 'ステータス',
      visibility: '可視性',
      createdAt: '作成日時',
    },
  },
} as const;

export default indicatorComposer;
