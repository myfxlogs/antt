const dashboard = {
  dashboard: {
    welcome: 'Chào mừng trở lại, {{name}}',
    subtitle: 'FX & AI quant — tổng quan tài khoản và lối tắt bên dưới.',
    bindAccount: 'Liên kết tài khoản',
    accountOverview: 'Tổng quan tài khoản',
    accountList: 'Danh sách tài khoản',
    viewAll: 'Xem tất cả',
    noAccounts: 'Chưa có tài khoản. Hãy liên kết tài khoản giao dịch để dùng chiến lược và lịch chạy.',
    emptyBindCta: 'Liên kết ngay',
    emptyWorkspaceCta: 'Xem workspace chiến lược',
    emptyOverview: {
      message: 'Chưa liên kết tài khoản giao dịch',
      description: 'Sau khi liên kết bạn xem vốn thời gian thực và chạy lịch; vẫn có thể xem mẫu và AI.',
    },
    stats: {
      totalEquity: 'Tổng vốn',
      connected: 'Đang kết nối',
      accountCount: 'Số tài khoản',
      totalProfit: 'Tổng lãi/lỗ thả nổi',
    },
    fields: {
      balance: 'Số dư',
      equity: 'Vốn',
      floating: 'Thả nổi',
    },
    accountStatus: {
      disabled: 'Đã tắt',
      connected: 'Đã kết nối',
      connecting: 'Đang kết nối',
      disconnected: 'Chưa kết nối',
    },
    quickActions: {
      title: 'Thao tác nhanh',
      trading: 'Giao dịch',
      market: 'Thị trường',
      accounts: 'Tài khoản',
      analytics: 'Phân tích',
      bindAccount: 'Liên kết',
      closePosition: 'Đóng lệnh',
    },
  taskHub: {
    title: 'Tôi muốn…',
    subtitle: 'Theo mục tiêu—không cần nhớ tên module (mục ẩn khi tắt feature flag)',
    go: 'Đi',
    cards: {
      createStrategy: { title: 'Tạo chiến lược', desc: 'Bắt đầu từ mẫu, chỉnh tham số và liên kết tài khoản.' },
      aiWriteStrategy: { title: 'Nhờ AI viết chiến lược', desc: 'Tranh luận, AI hệ thống và cấu hình agent.' },
      backtestStrategy: { title: 'Backtest chiến lược có sẵn', desc: 'Vào trang mẫu, chọn chiến lược và chạy backtest.' },
      runSchedule: { title: 'Đưa lịch chiến lược lên chạy', desc: 'Tạo lịch cron và triển khai môi trường.' },
      monitorRunning: { title: 'Xem chiến lược đang chạy', desc: 'Tổng quan workspace: lịch và sức khỏe.' },
      analyzeLosses: { title: 'Phân tích vì sao lỗ', desc: 'Lãi/lỗ, tỷ thắng và drawdown theo tài khoản.' },
    },
  },
  onboarding: {
    title: 'Bắt đầu',
    subtitle: 'Thứ tự: tài khoản → AI → chiến lược & backtest → thử nghiệm & lịch. Thẻ hiển thị Xong khi đủ điều kiện.',
    done: 'Xong',
    todo: 'Chưa xong',
    cta: 'Tiếp tục',
    view: 'Mở',
    aiSkip: 'Bỏ qua cấu hình AI',
    cards: {
      connectAccount: {
        title: 'Liên kết tài khoản giao dịch',
        desc: 'Liên kết MT4/MT5 và ở trạng thái đã kết nối.',
      },
      aiConfig: {
        title: 'Cấu hình AI',
        desc: 'Đặt khóa và mô hình trong System AI hoặc gán mô hình cho agent; có thể bỏ qua.',
      },
      createStrategy: {
        title: 'Tạo chiến lược',
        desc: 'Lưu bản nháp hoặc mẫu riêng từ trang mẫu chiến lược.',
      },
      runBacktest: {
        title: 'Chạy backtest',
        desc: 'Hoàn thành ít nhất một lần backtest thành công từ trang mẫu.',
      },
      optimizeExperiment: {
        title: 'Thử nghiệm tham số',
        desc: 'Tạo ít nhất một thử nghiệm chiến lược.',
      },
      startSchedule: {
        title: 'Tạo lịch chạy',
        desc: 'Tạo lịch chiến lược (mặc định không tự bật giao dịch thật).',
      },
    },
  },
  },
} as const;

export default dashboard;
