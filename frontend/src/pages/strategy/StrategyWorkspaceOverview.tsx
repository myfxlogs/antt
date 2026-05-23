import type { ReactNode } from 'react';
import { useState } from 'react';
import { Alert, Button, Card, Col, Row, Typography } from 'antd';
import {
  IconList,
  IconBolt,
  IconFlask,
  IconWaveSine,
  IconArchive,
} from '@tabler/icons-react';
import { useNavigate } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import { PRIMARY_GRADIENT } from '@/components/common/GradientButton';
import { isFeatureEnabled, type FeatureToken } from '@/config/features';

const { Title, Paragraph } = Typography;

const WORKSPACE_PLAYBOOK_LS = 'anttrader.strategy.workspace.playbook.v1.dismissed';

type CardDef = {
  key: string;
  feature: FeatureToken;
  path: string;
  titleKey: string;
  bodyKey: string;
  icon: ReactNode;
};

export default function StrategyWorkspaceOverview() {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const [playbookOpen, setPlaybookOpen] = useState(() => {
    if (typeof window === 'undefined') return true;
    try {
      return !localStorage.getItem(WORKSPACE_PLAYBOOK_LS);
    } catch {
      return true;
    }
  });

  const cards: CardDef[] = [
    {
      key: 'templates',
      feature: 'strategy',
      path: '/strategy/templates',
      titleKey: 'strategy.workspace.cards.templates.title',
      bodyKey: 'strategy.workspace.cards.templates.body',
      icon: <IconList size={28} stroke={1.5} />,
    },
    {
      key: 'schedules',
      feature: 'strategy',
      path: '/strategy/schedules',
      titleKey: 'strategy.workspace.cards.schedules.title',
      bodyKey: 'strategy.workspace.cards.schedules.body',
      icon: <IconBolt size={28} stroke={1.5} />,
    },
    {
      key: 'experiments',
      feature: 'strategy_experiment',
      path: '/strategy/experiments',
      titleKey: 'strategy.workspace.cards.experiments.title',
      bodyKey: 'strategy.workspace.cards.experiments.body',
      icon: <IconFlask size={28} stroke={1.5} />,
    },
    {
      key: 'marketRegime',
      feature: 'market_regime',
      path: '/strategy/market-regime',
      titleKey: 'strategy.workspace.cards.marketRegime.title',
      bodyKey: 'strategy.workspace.cards.marketRegime.body',
      icon: <IconWaveSine size={28} stroke={1.5} />,
    },
    {
      key: 'assets',
      feature: 'strategy_asset',
      path: '/strategy/assets',
      titleKey: 'strategy.workspace.cards.assets.title',
      bodyKey: 'strategy.workspace.cards.assets.body',
      icon: <IconArchive size={28} stroke={1.5} />,
    },
  ];

  const visible = cards.filter((c) => isFeatureEnabled(c.feature));

  return (
    <div style={{ paddingBottom: 24 }}>
      <div className="mb-6">
        <Title level={4} style={{ marginBottom: 8 }}>
          {t('strategy.workspace.title')}
        </Title>
        <Paragraph type="secondary" style={{ marginBottom: 0 }}>
          {t('strategy.workspace.subtitle')}
        </Paragraph>
      </div>
      {playbookOpen ? (
        <Alert
          type="info"
          showIcon
          closable
          className="mb-4"
          message={t('strategy.workspace.playbook.title')}
          description={
            <div style={{ whiteSpace: 'pre-line' }}>{t('strategy.workspace.playbook.body')}</div>
          }
          onClose={() => {
            try {
              localStorage.setItem(WORKSPACE_PLAYBOOK_LS, '1');
            } catch {
              /* ignore */
            }
            setPlaybookOpen(false);
          }}
        />
      ) : null}
      <Row gutter={[16, 16]}>
        {visible.map((c) => (
          <Col xs={24} sm={12} lg={8} key={c.key}>
            <Card
              hoverable
              styles={{ body: { padding: 20 } }}
              onClick={() => navigate(c.path)}
            >
              <div className="flex gap-4 items-start">
                <div
                  className="shrink-0 w-12 h-12 rounded-xl flex items-center justify-center text-white"
                  style={{ background: PRIMARY_GRADIENT }}
                >
                  {c.icon}
                </div>
                <div className="min-w-0 flex-1">
                  <div className="font-semibold text-base mb-1" style={{ color: '#141D22' }}>
                    {t(c.titleKey)}
                  </div>
                  <div className="text-sm mb-3" style={{ color: '#5A6B75' }}>
                    {t(c.bodyKey)}
                  </div>
                  <Button type="link" size="small" className="p-0 h-auto">
                    {t('strategy.workspace.cards.open')}
                  </Button>
                </div>
              </div>
            </Card>
          </Col>
        ))}
      </Row>
    </div>
  );
}
