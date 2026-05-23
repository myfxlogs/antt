import { create } from 'zustand';

export interface ResearchTask {
  id: string;
  kind: string;
  status: 'queued' | 'running' | 'succeeded' | 'failed' | 'cancelled';
  progress: number;
  subjectKind?: string;
  subjectId?: string;
  error?: string;
}

interface ResearchContext {
  accountId: string;
  symbol: string;
  timeframe: string;
}

interface ResearchState {
  context: ResearchContext | null;
  setContext: (ctx: ResearchContext) => void;
  tasks: ResearchTask[];
  addTask: (task: ResearchTask) => void;
  updateTask: (id: string, update: Partial<ResearchTask>) => void;
  sidebarCollapsed: boolean;
  toggleSidebar: () => void;
}

export const useResearchStore = create<ResearchState>((set) => ({
  context: null,
  setContext: (ctx) => set({ context: ctx }),
  tasks: [],
  addTask: (task) => set((s) => ({ tasks: [...s.tasks, task] })),
  updateTask: (id, update) =>
    set((s) => ({
      tasks: s.tasks.map((t) => (t.id === id ? { ...t, ...update } : t)),
    })),
  sidebarCollapsed: false,
  toggleSidebar: () => set((s) => ({ sidebarCollapsed: !s.sidebarCollapsed })),
}));
