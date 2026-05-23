const product = {
  product: {
    compliance: {
      title: 'Cảnh báo rủi ro',
      oneLiner: 'Quá khứ không đảm bảo tương lai.',
      body:
        'Kết quả lịch sử, backtest, điểm số, nhãn thị trường và gợi ý AI không đảm bảo tương lai. Giao dịch thật cần xác nhận của bạn và kiểm soát rủi ro phía backend.',
    },
    ai: {
      notAdviceShort: 'AI chỉ mang tính gợi ý, không đảm bảo. Xuất bản, lịch trình và lệnh vẫn cần xác nhận và kiểm rủi ro.',
    },
    mcp: {
      diagnosticPanel: 'Ánh xạ kỹ thuật (chẩn đoán)',
      diagnosticHint: 'Tên dịch vụ/RPC dùng để xử lý sự cố.',
    },
    diagnostic: {
      runIdLabel: 'Mã tham chiếu chạy',
      supportNote: 'Ghi chú',
      hint: 'Cung cấp cho hỗ trợ; không phải lệnh giao dịch.',
    },
    empty: {
      bindAccountTitle: 'Kết nối tài khoản để mở khóa workspace',
      bindAccountDesc: 'Sau khi liên kết MT, bạn có thể dùng chiến lược, backtest, thử nghiệm và lịch trình.',
    },
  },
} as const;

export default product;
