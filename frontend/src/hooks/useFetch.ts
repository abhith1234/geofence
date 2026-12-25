import { useCallback, useEffect, useRef, useState } from 'react'

export interface FetchState<T> {
  data: T | undefined
  loading: boolean
  error: string | null
  reload: () => void
}

/** Runs fetcher on mount and whenever deps change; ignores stale responses. */
export function useFetch<T>(fetcher: () => Promise<T>, deps: unknown[]): FetchState<T> {
  const [data, setData] = useState<T>()
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [tick, setTick] = useState(0)
  const latest = useRef(0)

  // eslint-disable-next-line react-hooks/exhaustive-deps
  const run = useCallback(fetcher, deps)

  useEffect(() => {
    const id = ++latest.current
    setLoading(true)
    run()
      .then((d) => {
        if (id !== latest.current) return
        setData(d)
        setError(null)
      })
      .catch((e: unknown) => {
        if (id !== latest.current) return
        setError(e instanceof Error ? e.message : 'Something went wrong')
      })
      .finally(() => {
        if (id === latest.current) setLoading(false)
      })
  }, [run, tick])

  const reload = useCallback(() => setTick((t) => t + 1), [])
  return { data, loading, error, reload }
}
