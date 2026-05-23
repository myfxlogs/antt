import { useCallback } from 'react';
import { useResearchStore } from '../state/researchStore';

/**
 * Hook that reads/writes the research context (account, symbol, timeframe)
 * from the Zustand store. Returns the context + typed setters.
 */
export function useResearchContext() {
  const context = useResearchStore((s) => s.context);
  const setContext = useResearchStore((s) => s.setContext);

  const setAccountId = useCallback(
    (accountId: string) => setContext({ accountId, symbol: context?.symbol ?? '', timeframe: context?.timeframe ?? 'H1' }),
    [context, setContext],
  );

  const setSymbol = useCallback(
    (symbol: string) => setContext({ accountId: context?.accountId ?? '', symbol, timeframe: context?.timeframe ?? 'H1' }),
    [context, setContext],
  );

  const setTimeframe = useCallback(
    (timeframe: string) => setContext({ accountId: context?.accountId ?? '', symbol: context?.symbol ?? '', timeframe }),
    [context, setContext],
  );

  return {
    context,
    setContext,
    accountId: context?.accountId,
    symbol: context?.symbol,
    timeframe: context?.timeframe,
    setAccountId,
    setSymbol,
    setTimeframe,
  };
}
