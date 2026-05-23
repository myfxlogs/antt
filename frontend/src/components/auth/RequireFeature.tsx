import type { ReactNode } from 'react';
import { Navigate } from 'react-router-dom';
import { isFeatureEnabled, type FeatureToken } from '@/config/features';

const STRATEGY_HUB_FEATURES: FeatureToken[] = [
  'strategy',
  'strategy_experiment',
  'market_regime',
  'strategy_asset',
];

export function RequireAnyFeature({
  features,
  children,
}: {
  features: FeatureToken[];
  children: ReactNode;
}) {
  if (!features.some((f) => isFeatureEnabled(f))) {
    return <Navigate to="/" replace />;
  }
  return <>{children}</>;
}

/** 策略工作台入口：任一策略域能力开启即可访问 `/strategy/*`。 */
export function RequireStrategyHub({ children }: { children: ReactNode }) {
  return (
    <RequireAnyFeature features={STRATEGY_HUB_FEATURES}>
      {children}
    </RequireAnyFeature>
  );
}

export default function RequireFeature({
  feature,
  children,
}: {
  feature: FeatureToken;
  children: ReactNode;
}) {
  if (!isFeatureEnabled(feature)) {
    return <Navigate to="/" replace />;
  }
  return <>{children}</>;
}
