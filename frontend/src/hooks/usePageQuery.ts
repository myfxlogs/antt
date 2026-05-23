import { useCallback, useEffect, useState } from 'react';

export type UsePageQueryResult<T> = {
  data: T | undefined;
  loading: boolean;
  error: unknown;
  /** 重新执行 fetcher（例如变更后刷新列表） */
  refetch: () => void;
};

/**
 * 页面级 unary 首屏/列表拉取：统一 loading / error / refetch。
 * 落实 **落地计划 WP3.3** 与专项 **§9.3** 的第一步；Job/SSE 仍用专用 hooks（如 `useWatchBacktestRun`）。
 *
 * @param fetcher 须用 `useCallback` 包装，且闭包捕获所有会触发重拉取的依赖。
 */
export function usePageQuery<T>(fetcher: () => Promise<T>): UsePageQueryResult<T> {
  const [tick, setTick] = useState(0);
  const [data, setData] = useState<T | undefined>(undefined);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<unknown>(undefined);

  const refetch = useCallback(() => {
    setTick((n) => n + 1);
  }, []);

  useEffect(() => {
    let cancelled = false;
    const run = async () => {
      setLoading(true);
      setError(undefined);
      try {
        const result = await fetcher();
        if (!cancelled) setData(result);
      } catch (e) {
        if (!cancelled) setError(e);
      } finally {
        if (!cancelled) setLoading(false);
      }
    };
    void run();
    return () => {
      cancelled = true;
    };
  }, [fetcher, tick]);

  return { data, loading, error, refetch };
}
