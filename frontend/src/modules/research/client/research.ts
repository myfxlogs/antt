import { createClient } from '@connectrpc/connect';
import { transport } from '@/client/transport';

// Research service descriptors (generated from proto)
import { ResearchDatasetService } from '@/gen/research_dataset_pb';
import { ResearchFactorService } from '@/gen/research_factor_pb';
import { ResearchSignalService } from '@/gen/research_signal_pb';
import { ResearchModelService } from '@/gen/research_model_pb';
import { ResearchRobustnessService } from '@/gen/research_robustness_pb';
import { ResearchReportService } from '@/gen/research_report_pb';
import { ResearchHypothesisService } from '@/gen/research_hypothesis_pb';
import { ResearchTaskService } from '@/gen/research_task_pb';
import { ResearchUniverseService } from '@/gen/research_universe_pb';
import { ResearchLineageService } from '@/gen/research_lineage_pb';
import { ResearchFeatureSetService } from '@/gen/research_feature_set_pb';
import { ResearchPaperTradingService } from '@/gen/research_paper_trading_pb';

/** Aggregated client for all 12 research services. */
export const researchClient = {
  dataset: createClient(ResearchDatasetService, transport),
  factor: createClient(ResearchFactorService, transport),
  signal: createClient(ResearchSignalService, transport),
  model: createClient(ResearchModelService, transport),
  robustness: createClient(ResearchRobustnessService, transport),
  report: createClient(ResearchReportService, transport),
  hypothesis: createClient(ResearchHypothesisService, transport),
  task: createClient(ResearchTaskService, transport),
  universe: createClient(ResearchUniverseService, transport),
  lineage: createClient(ResearchLineageService, transport),
  featureSet: createClient(ResearchFeatureSetService, transport),
  paperTrading: createClient(ResearchPaperTradingService, transport),
} as const;

/**
 * Hard-delete a research dataset (REST endpoint, not a proto RPC).
 * Uses the same auth token as the Connect transport.
 */
export async function deleteResearchDataset(id: string): Promise<void> {
  const token = localStorage.getItem('access_token') || '';
  const resp = await fetch(`/antrader.ResearchDatasetService/${encodeURIComponent(id)}`, {
    method: 'DELETE',
    headers: { Authorization: token ? `Bearer ${token}` : '' },
  });
  if (!resp.ok) throw new Error(`HTTP ${resp.status}`);
}

/** Typed shape of the research client. */
export type ResearchClient = typeof researchClient;

/** Re-export the raw service descriptors for advanced usage. */
export {
  ResearchDatasetService,
  ResearchFactorService,
  ResearchSignalService,
  ResearchModelService,
  ResearchRobustnessService,
  ResearchReportService,
  ResearchHypothesisService,
  ResearchTaskService,
  ResearchUniverseService,
  ResearchLineageService,
  ResearchFeatureSetService,
  ResearchPaperTradingService,
};
