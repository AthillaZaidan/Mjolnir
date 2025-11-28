import {
  useEffect,
  useCallback,
  useMemo,
  useState,
  type ReactNode,
} from "react";
import { SearchContext, type SearchContextProps } from "./searchContext";

export type Book = {
  id: string;
  title: string;
  cover: string;
  txt: string;
};

export interface IBooksResponse {
  status: string;
  results: Book[];
  total: number;
  limit: number;
  offset: number;
}

export function SearchProvider({ children }: { children: ReactNode }) {
  const [query, setQuery] = useState("");
  const [books, setBooks] = useState<Book[]>([]);
  const [total, setTotal] = useState(0);
  const [limit, setLimit] = useState(12);
  const [offset, setOffset] = useState(0);
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const currentPage = useMemo(
    () => Math.floor(offset / limit) + 1,
    [offset, limit]
  );
  const totalPages = useMemo(() => Math.ceil(total / limit), [total, limit]);

  const fetchBooks = useCallback(
    async (limitt?: number, offsett?: number, queryy?: string) => {
      setIsLoading(true);
      setError(null);
      try {
        const res = await fetch(
          `${import.meta.env.VITE_API_URL}/books?limit=${
            limitt ? limitt : limit
          }&offset=${offsett ? offsett : offset}&query=${encodeURIComponent(
            queryy ? queryy : query
          )}`
        );
        if (!res.ok) {
          throw new Error(`Fetch gagal: ${res.status}`);
        }
        const data = (await res.json()) as IBooksResponse;
        setBooks(data.results);
        setTotal(data.total);
        setLimit(data.limit);
        setOffset(data.offset);
      } catch (err) {
        setError(err instanceof Error ? err.message : "Error");
        setBooks([]);
      } finally {
        setIsLoading(false);
      }
    },
    [limit, offset, query]
  );

  const search = useCallback(
    (value?: string) => {
      const next = value ?? query;
      setQuery(next);
      window.dispatchEvent(new CustomEvent("slides", { detail: 1 }));
    },
    [query]
  );

  useEffect(() => {
    fetchBooks();
  }, [fetchBooks]);

  useEffect(() => {
    fetchBooks(limit, 0, query);
  }, [query, limit, fetchBooks]);

  const goToPage = useCallback(
    (page: number) => {
      const newOffset = (page - 1) * limit;
      fetchBooks(limit, newOffset);
    },
    [limit, query, fetchBooks]
  );

  const nextPage = useCallback(() => {
    if (currentPage < totalPages) {
      goToPage(currentPage + 1);
    }
  }, [currentPage, totalPages, goToPage]);

  const prevPage = useCallback(() => {
    if (currentPage > 1) {
      goToPage(currentPage - 1);
    }
  }, [currentPage, goToPage]);

  const changeLimit = useCallback(
    (newLimit: number) => {
      fetchBooks(newLimit, 0); // Reset to first page
    },
    [query, fetchBooks]
  );

  const value = useMemo<SearchContextProps>(
    () => ({
      query,
      setQuery,
      search,
      books,
      total,
      limit,
      offset,
      fetchBooks,
      isLoading,
      error,
      currentPage,
      totalPages,
      goToPage,
      nextPage,
      prevPage,
      changeLimit,
    }),
    [
      query,
      search,
      books,
      total,
      limit,
      offset,
      currentPage,
      totalPages,
      goToPage,
      nextPage,
      prevPage,
      changeLimit,
      fetchBooks,
      isLoading,
      error,
    ]
  );

  return (
    <SearchContext.Provider value={value}>{children}</SearchContext.Provider>
  );
}
