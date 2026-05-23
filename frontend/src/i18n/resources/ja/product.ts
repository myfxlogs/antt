const product = {
  product: {
    compliance: {
      title: 'リスク注意',
      oneLiner: '過去の実績は将来を保証しません。',
      body:
        '過去の成績・バックテスト・スコア・レジーム表示・AI の提案は将来を保証しません。実売は本人確認とバックエンドのリスクゲートが必要です。',
    },
    ai: {
      notAdviceShort: 'AI は提案にすぎず保証ではありません。公開・スケジュール・注文は確認とリスク審査が必要です。',
    },
    mcp: {
      diagnosticPanel: '技術マッピング（診断）',
      diagnosticHint: 'サービス/RPC 名はトラブルシュート用です。',
    },
    diagnostic: {
      runIdLabel: '実行参照 ID',
      supportNote: '説明',
      hint: 'サポート用。取引指示ではありません。',
    },
    empty: {
      bindAccountTitle: '口座を接続してワークスペースを有効化',
      bindAccountDesc: 'MT 口座を接続すると、戦略・バックテスト・実験・スケジュールが利用できます。',
    },
  },
} as const;

export default product;
