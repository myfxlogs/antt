import { Alert } from 'antd';
import { useTranslation } from 'react-i18next';

/** §4.3.5 / P5：历史表现不代表未来；不暗示收益保证。 */
export function ProductComplianceBanner() {
  const { t } = useTranslation();
  return (
    <Alert
      type="info"
      showIcon
      banner
      className="!mb-3"
      title={t('product.compliance.title')}
      description={t('product.compliance.body')}
    />
  );
}
