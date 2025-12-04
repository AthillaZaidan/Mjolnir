import { createContext, type Dispatch, type SetStateAction } from "react";
import type { Book, SearchType } from "./SearchProvider";

export type SearchContextProps = {
  query: string;
  setQuery: (value: string) => void;
  books: Book[];
  total: number;
  limit: number;
  offset: number;
  fetchBooks: (limit: number, offset: number, query: string) => Promise<void>;
  isLoading: boolean;
  error: string | null;
  currentPage: number;
  totalPages: number;
  nextPage: () => void;
  prevPage: () => void;
  imageOrText: boolean;
  setImageOrText: Dispatch<SetStateAction<boolean>>;
  fetchBooksByFile: (file: File) => Promise<void>;
  searchType: SearchType;
  uploadedDocTitle: string | null;
};

export const SearchContext = createContext<SearchContextProps | null>(null);
