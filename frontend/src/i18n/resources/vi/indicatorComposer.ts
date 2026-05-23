const indicatorComposer = {
  indicatorComposer: {
    pageTitle: 'Trình soạn chỉ báo',
    pageSubtitle: 'Viết biểu thức DSL, xác thực và tạo gói chỉ báo tái sử dụng',
    playbook: {
      title: 'Trang này làm gì',
      body: 'Sử dụng DSL chỉ báo để tạo biểu thức chỉ báo phức hợp. Sau khi xác thực, tạo gói chỉ báo cho thí nghiệm chiến lược và backtest. Đóng để ẩn mẹo (lưu trong bộ nhớ cục bộ trình duyệt).',
    },
    actions: {
      loadExample: 'Tải mẫu',
      validate: 'Xác thực DSL',
      create: 'Tạo gói',
      refresh: 'Làm mới',
    },
    errors: {
      invalidJSON: 'DSL không phải JSON hợp lệ',
      validateFailed: 'Xác thực DSL thất bại',
      nameRequired: 'Tên gói là bắt buộc',
    },
    messages: {
      createSuccess: 'Tạo gói thành công',
      createFailed: 'Tạo gói thất bại',
      evalSuccess: 'Đánh giá hoàn tất',
      evalFailed: 'Đánh giá thất bại',
    },
    editor: {
      help: 'Chỉnh sửa DSL chỉ báo (định dạng JSON) bên dưới, sau đó nhấp "Xác thực DSL" để kiểm tra cú pháp.',
    },
    validate: {
      valid: 'DSL hợp lệ',
      invalid: 'DSL không hợp lệ',
    },
    cards: {
      editor: 'Trình soạn DSL',
      testRun: 'Đánh giá',
      myPackages: 'Gói của tôi',
    },
    create: {
      title: 'Tạo gói',
      namePlaceholder: 'Tên gói',
      descPlaceholder: 'Mô tả (tùy chọn)',
      visibilityPrivate: 'Riêng tư',
      visibilityPublic: 'Công khai',
      submit: 'Tạo',
      cancel: 'Hủy',
    },
    eval: {
      form: {
        package: 'Gói',
        packagePlaceholder: 'Chọn gói',
        account: 'Tài khoản',
        symbol: 'Mã',
        timeframe: 'Khung thời gian',
        count: 'Số nến',
      },
      columns: { key: 'Chỉ báo', value: 'Giá trị' },
      actions: { run: 'Chạy đánh giá' },
    },
    table: {
      name: 'Tên',
      version: 'Phiên bản',
      outputs: 'Đầu ra',
      status: 'Trạng thái',
      visibility: 'Hiển thị',
      createdAt: 'Ngày tạo',
    },
  },
} as const;

export default indicatorComposer;
