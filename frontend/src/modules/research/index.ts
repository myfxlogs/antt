// ── Research module barrel export ──

// Layout
export { default as ResearchShell } from './layout/ResearchShell';
export { default as ContextCapsule } from './layout/ContextCapsule';

// State
export { useResearchStore, type ResearchContext, type ResearchTask } from './state/researchStore';

// Client
export { researchClient, type ResearchClient } from './client/research';

// Hooks
export { useResearchContext } from './hooks/useResearchContext';

// Routes
export { default as researchRoutes } from './routes';

// i18n
export { researchEn, researchZhCN } from './i18n/research';
