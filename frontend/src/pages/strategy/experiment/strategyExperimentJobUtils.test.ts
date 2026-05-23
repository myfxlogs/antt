import { describe, expect, it } from 'vitest';
import type { JobEvent } from '@/client/job';
import { lastMeaningfulJobEvent, pipelineStepIndex } from './strategyExperimentJobUtils';

const ev = (o: Partial<JobEvent>): JobEvent => o as JobEvent;

describe('pipelineStepIndex', () => {
  it('maps terminal types to completed step', () => {
    expect(pipelineStepIndex('anything', 'completed')).toBe(5);
    expect(pipelineStepIndex('failed', 'x')).toBe(5);
  });

  it('maps stages', () => {
    expect(pipelineStepIndex('expand_space', 'progress')).toBe(0);
    expect(pipelineStepIndex('regime_detect', 'progress')).toBe(1);
    expect(pipelineStepIndex('candidate_enqueue', 'progress')).toBe(2);
    expect(pipelineStepIndex('backtest_running', 'progress')).toBe(3);
    expect(pipelineStepIndex('ranking', 'progress')).toBe(4);
  });
});

describe('lastMeaningfulJobEvent', () => {
  it('skips ping and snapshot', () => {
    const list = [ev({ type: 'ping' }), ev({ type: 'snapshot' }), ev({ type: 'progress', stage: 'ranking' })];
    expect(lastMeaningfulJobEvent(list)?.stage).toBe('ranking');
  });

  it('returns undefined for empty', () => {
    expect(lastMeaningfulJobEvent([])).toBeUndefined();
  });
});
