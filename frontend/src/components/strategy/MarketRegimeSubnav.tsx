import { Segmented } from 'antd';
import { useLocation, useNavigate } from 'react-router-dom';
import { useTranslation } from 'react-i18next';

const PATH_DETECT = '/strategy/market-regime';
const PATH_MODELS = '/strategy/market-regime/models';
const PATH_INDICATORS = '/strategy/market-regime/indicators';
const PATH_COMPOSER = '/strategy/market-regime/indicators/composer';

export default function MarketRegimeSubnav() {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const { pathname } = useLocation();

  const segment = pathname.startsWith(PATH_COMPOSER)
    ? 'composer'
    : pathname.startsWith(PATH_MODELS)
      ? 'models'
      : pathname.startsWith(PATH_INDICATORS)
        ? 'indicators'
        : 'detect';

  return (
    <div style={{ marginBottom: 16 }}>
      <Segmented
        value={segment}
        options={[
          { label: t('strategy.marketRegimeNav.detect'), value: 'detect' },
          { label: t('strategy.marketRegimeNav.models'), value: 'models' },
          { label: t('strategy.marketRegimeNav.indicators'), value: 'indicators' },
          { label: t('strategy.marketRegimeNav.composer'), value: 'composer' },
        ]}
        onChange={(v) => {
          if (v === 'detect') navigate(PATH_DETECT);
          else if (v === 'models') navigate(PATH_MODELS);
          else if (v === 'indicators') navigate(PATH_INDICATORS);
          else navigate(PATH_COMPOSER);
        }}
        block
      />
    </div>
  );
}
