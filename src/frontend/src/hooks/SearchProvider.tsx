import {
  useCallback,
  useMemo,
  useState,
  type ReactNode,
} from "react";
import { SearchContext, type SearchContextValue } from "./searchContext";

export function SearchProvider({ children }: { children: ReactNode }) {
  const [query, setQuery] = useState("");

  const search = useCallback(
    (value?: string) => {
      const next = value ?? query;
      setQuery(next);
      window.dispatchEvent(new CustomEvent("slides", { detail: 1 }));
    },
    [query]
  );

  const value = useMemo<SearchContextValue>(
    () => ({
      query,
      setQuery,
      search,
    }),
    [query, search]
  );

  return (
    <SearchContext.Provider value={value}>{children}</SearchContext.Provider>
  );
}
