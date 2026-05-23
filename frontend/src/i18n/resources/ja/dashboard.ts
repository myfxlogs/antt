const dashboard = {
  dashboard: {
    welcome: 'おかえりなさい、{{name}}',
    subtitle: 'FX／AI クオンツ作業台 — 口座概要と下のクイック入口。',
    bindAccount: '口座を連携',
    accountOverview: '口座概要',
    accountList: '口座一覧',
    viewAll: 'すべて表示',
    noAccounts: '口座がありません。先に取引口座を連携すると戦略・スケジュール機能が使えます。',
    emptyBindCta: '口座を連携',
    emptyWorkspaceCta: '戦略ワークスペースを見る',
    emptyOverview: {
      message: '取引口座がまだ連携されていません',
      description: '連携後は有効証拠金やポジションを確認しスケジュールを実行できます。未連携でもテンプレートと AI は閲覧できます。',
    },
    stats: {
      totalEquity: '有効証拠金合計',
      connected: '接続中',
      accountCount: '口座数',
      totalProfit: '含み損益合計',
    },
    fields: {
      balance: '残高',
      equity: '有効証拠金',
      floating: '含み',
    },
    accountStatus: {
      disabled: '無効',
      connected: '接続済み',
      connecting: '接続中',
      disconnected: '未接続',
    },
    quickActions: {
      title: 'クイック操作',
      trading: '取引',
      market: '相場',
      accounts: '口座',
      analytics: '分析',
      bindAccount: '連携',
      closePosition: '決済',
    },
  taskHub: {
    title: 'やりたいこと',
    subtitle: '目的から画面へ（モジュール名を覚えなくてよい／機能フラグで非表示の項目あり）',
    go: '開く',
    cards: {
      createStrategy: { title: '戦略を作る', desc: 'テンプレートから始め、パラメータと口座を設定。' },
      aiWriteStrategy: { title: 'AI に戦略作成を手伝ってもらう', desc: 'ディベート、システム AI、エージェント設定。' },
      backtestStrategy: { title: '既存戦略をバックテスト', desc: 'テンプレート画面で戦略を選び検証を実行。' },
      runSchedule: { title: '戦略スケジュールを本番投入', desc: '定期実行を作成し環境へデプロイ。' },
      monitorRunning: { title: '稼働中の戦略を確認', desc: 'ワークスペースでスケジュールと健全性を俯瞰。' },
      analyzeLosses: { title: 'なぜ損したか分析', desc: '損益・勝率・ドローダウンで口座と戦略を把握。' },
    },
  },
  onboarding: {
    title: 'はじめのタスク',
    subtitle: '口座 → AI → 戦略とバックテスト → 実験とスケジュールの順。条件を満たすと「完了」と表示されます。',
    done: '完了',
    todo: '未完了',
    cta: '進む',
    view: '開く',
    aiSkip: 'AI 設定をスキップ',
    cards: {
      connectAccount: {
        title: '取引口座を連携',
        desc: 'MT4/MT5 を連携し「接続済み」にします。',
      },
      aiConfig: {
        title: 'AI を設定',
        desc: 'システム AI でキーとモデル、またはエージェントにモデルを割り当てます。不要ならスキップ可。',
      },
      createStrategy: {
        title: '戦略を作成',
        desc: 'テンプレートから下書きを保存するなど、自分用の戦略を用意します。',
      },
      runBacktest: {
        title: 'バックテストを実行',
        desc: 'テンプレート画面から少なくとも 1 回成功したバックテストを実行します。',
      },
      optimizeExperiment: {
        title: 'パラメータ実験',
        desc: '戦略実験を 1 件以上作成します。',
      },
      startSchedule: {
        title: 'スケジュールを作成',
        desc: 'スケジュールを作成します（既定では自動で実売有効化しません）。',
      },
    },
  },
  },
} as const;

export default dashboard;
