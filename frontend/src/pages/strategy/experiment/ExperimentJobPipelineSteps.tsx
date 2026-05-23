import { Card, Steps } from 'antd';
import { useTranslation } from 'react-i18next';
import type { JobEvent } from '@/client/job';
import type { StrategyExperiment } from '@/client/strategyExperiment';
import { lastMeaningfulJobEvent, pipelineStepIndex } from './strategyExperimentJobUtils';

export function ExperimentJobPipelineSteps({ events, experiment }: { events: JobEvent[]; experiment?: StrategyExperiment }) {
  const { t } = useTranslation();
  const last = lastMeaningfulJobEvent(events);
  const lastStage = String(last?.stage || '');
  const lastType = String(last?.type || '');
  let current = pipelineStepIndex(lastStage, lastType);
  const st = String(experiment?.status || '').toUpperCase();
  if (!last && (st === 'SUCCEEDED' || st === 'FAILED' || st === 'CANCELLED')) {
    current = 5;
  }
  const stepsStatus =
    st === 'FAILED' || lastType === 'failed'
      ? 'error'
      : st === 'CANCELLED' || lastType === 'cancelled'
        ? 'error'
        : undefined;
  const items = [
    { title: t('strategy.experimentWorkspace.jobPipeline.expand_space') },
    { title: t('strategy.experimentWorkspace.jobPipeline.regime_detect') },
    { title: t('strategy.experimentWorkspace.jobPipeline.candidate_enqueue') },
    { title: t('strategy.experimentWorkspace.jobPipeline.candidate_batch') },
    { title: t('strategy.experimentWorkspace.jobPipeline.ranking') },
    { title: t('strategy.experimentWorkspace.jobPipeline.completed') },
  ];
  return (
    <Card title={t('strategy.experimentWorkspace.jobPipeline.title')}>
      <Steps size="small" current={current} status={stepsStatus} items={items} />
    </Card>
  );
}
