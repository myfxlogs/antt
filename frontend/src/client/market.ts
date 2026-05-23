import { marketClient } from './connect';
import type { Kline } from '../gen/market_pb';

export interface SymbolInfo {
  symbol: string;
  description?: string;
  currency?: string;
  digits?: number;
  tickSize?: number;
  tickValue?: number;
  contractSize?: number;
  minLot?: number;
  maxLot?: number;
  lotStep?: number;
}

const SYMBOLS_TIMEOUT_MS = 15_000;

function fetchWithTimeout<T>(promise: Promise<T>, ms: number, signal?: AbortSignal): Promise<T> {
  let timer: ReturnType<typeof setTimeout> | undefined;
  const timeout = new Promise<never>((_, reject) => {
    timer = setTimeout(() => reject(new Error('TIMEOUT')), ms);
  });
  const onAbort = new Promise<never>((_, reject) => {
    signal?.addEventListener('abort', () => reject(new Error('ABORTED')), { once: true });
  });
  return Promise.race([promise, timeout, onAbort]).finally(() => clearTimeout(timer));
}

export const marketApi = {
  getSymbols: async (accountId: string, signal?: AbortSignal): Promise<SymbolInfo[]> => {
    const response: any = await fetchWithTimeout(
      marketClient.getSymbols({ accountId }) as Promise<any>,
      SYMBOLS_TIMEOUT_MS,
      signal,
    );
    return (response.symbols || []).map((s: any) => ({
      symbol: s.symbol,
      description: s.description,
      currency: s.currency,
      digits: s.digits,
      tickSize: s.tickSize,
      tickValue: s.tickValue,
      contractSize: s.contractSize,
      minLot: s.minLot,
      maxLot: s.maxLot,
      lotStep: s.lotStep,
    }));
  },

  getKlines: async (params: { accountId: string; symbol: string; timeframe: string; count?: number }): Promise<Kline[]> => {
    const response: any = await marketClient.getKlines({
      accountId: params.accountId,
      symbol: params.symbol,
      timeframe: params.timeframe,
      from: '',
      to: '',
      count: params.count ?? 200,
    } as any);
    return (response.klines || []) as Kline[];
  },
};
