import type { JobEvent } from '@/client/job';

export { deferEffect } from '@/pages/strategy/lib/deferEffect';

/** Map worker `stage` (+ terminal `type`) to Ant Steps index (0..5). */
export function pipelineStepIndex(stage: string, eventType: string): number {
  const s = String(stage || '').toLowerCase();
  const ty = String(eventType || '').toLowerCase();
  if (ty === 'failed' || s === 'failed') return 5;
  if (ty === 'cancelled' || s === 'cancelled') return 5;
  if (ty === 'completed' || s === 'completed') return 5;
  if (s === 'ranking') return 4;
  if (
    s === 'candidate_scored' ||
    s === 'candidate_running' ||
    s === 'backtest_running' ||
    s === 'backtest_enqueue_error'
  ) {
    return 3;
  }
  if (s === 'candidate_enqueue') return 2;
  if (s === 'regime_detect') return 1;
  if (s === 'expand_space') return 0;
  return 0;
}

export function lastMeaningfulJobEvent(events: JobEvent[]): JobEvent | undefined {
  for (let i = events.length - 1; i >= 0; i--) {
    const ty = String(events[i]?.type || '').toLowerCase();
    if (ty !== 'ping' && ty !== 'snapshot') return events[i];
  }
  return undefined;
}
