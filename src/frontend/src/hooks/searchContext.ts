import { createContext } from "react";
import type { Book } from "./SearchProvider";

export type SearchContextProps = {
  query: string;
  setQuery: (value: string) => void;
  search: (value?: string) => void;
  books: Book[];
  total: number;
  limit: number;
  offset: number;
  fetchBooks: () => Promise<void>;
  isLoading: boolean;
  error: string | null;
  currentPage: number;
  totalPages: number;
  goToPage: (page: number) => void;
  nextPage: () => void;
  prevPage: () => void;
  changeLimit: (limit: number) => void;
};

export const SearchContext = createContext<SearchContextProps | null>(null);
