import type { RouteObject } from 'react-router-dom';
import { lazyPage } from '@/utils/lazyPage';

const ResearchShell = lazyPage(() => import('./layout/ResearchShell'));

const placeholder = (title: string) => (
  <div style={{
    display: 'flex', alignItems: 'center', justifyContent: 'center',
    height: '100vh', background: '#0d1117', color: '#484f58', fontSize: 14,
  }}>
    {title} — Coming soon
  </div>
);

/** Research module routes (React Router v6). */
const researchRoutes: RouteObject[] = [
  { path: 'workspaces', element: <ResearchShell /> },
  { path: 'datasets', element: placeholder('Datasets') },
  { path: 'factors', element: placeholder('Factors') },
  { path: 'models', element: placeholder('Models') },
  { path: 'reports', element: placeholder('Reports') },
];

export default researchRoutes;
