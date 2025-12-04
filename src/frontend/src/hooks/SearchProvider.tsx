import {
  useEffect,
  useCallback,
  useMemo,
  useState,
  type ReactNode,
} from "react";
import { SearchContext, type SearchContextProps } from "./searchContext";
import { toast } from "sonner";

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

export type ImageSearch = {
  id: string;
  title: string;
  cover: string;
  txt: string;
  scores: number;
};

export interface IImageSearchResponse {
  status: string;
  results: ImageSearch[];
}

const bookLimit = 12;

export type SearchType = "none" | "image" | "document";

export function SearchProvider({ children }: { children: ReactNode }) {
  const [query, setQuery] = useState("");
  const [books, setBooks] = useState<Book[]>([]);
  const [total, setTotal] = useState(0);
  const [limit, setLimit] = useState(12);
  const [offset, setOffset] = useState(0);
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [imageOrText, setImageOrText] = useState(false); // image true, false text
  const [searchType, setSearchType] = useState<SearchType>("none");
  const [uploadedDocTitle, setUploadedDocTitle] = useState<string | null>(null);

  const currentPage = useMemo(
    () => Math.floor(offset / limit) + 1,
    [offset, limit]
  );
  const totalPages = useMemo(() => Math.ceil(total / limit), [total, limit]);

  const fetchBooks = useCallback(
    async (limitt: number, offsett: number, queryy: string) => {
      setImageOrText(false);
      setIsLoading(true);
      setError(null);
      try {
        const res = await fetch(
          `${
            import.meta.env.VITE_API_URL
          }/books?limit=${limitt}&offset=${offsett}&query=${encodeURIComponent(
            queryy
          )}`
        );
        if (!res.ok) {
          toast.error("Failed to get books.");
          setImageOrText(false);
          // throw new Error(`Fetch gagal: ${res.status}`);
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
    []
  );

  const fetchBooksByFile = useCallback(
    async (file: File) => {
      setImageOrText(true);
      setIsLoading(true);
      setError(null);
      
      const isImage = file.type.startsWith('image/');
      const isText = file.type === 'text/plain' || file.name.endsWith('.txt');
      
      if (!isImage && !isText) {
        toast.error("Please upload an image or text file.");
        setIsLoading(false);
        setImageOrText(false);
        return;
      }

      // Set search type
      setSearchType(isImage ? "image" : "document");
      setUploadedDocTitle(null);

      try {
        let res: Response;
        
        if (isImage) {
          const formData = new FormData();
          formData.append("image", file);
          res = await fetch(`${import.meta.env.VITE_API_URL}/image`, {
            method: "POST",
            body: formData,
          });
        } else {
          // Text file - extract title from first line
          const text = await file.text();
          let firstLine = text.split('\n')[0]?.trim() || file.name.replace('.txt', '');
          
          // Remove trailing asterisks and clean up
          firstLine = firstLine.replace(/\*+\s*$/, '').trim();
          
          // Convert to Title Case (capitalize first letter of each word)
          const formatTitle = (str: string) => {
            return str
              .toLowerCase()
              .split(' ')
              .map(word => word.charAt(0).toUpperCase() + word.slice(1))
              .join(' ');
          };
          
          setUploadedDocTitle(formatTitle(firstLine));
          
          res = await fetch(`${import.meta.env.VITE_API_URL}/text`, {
            method: "POST",
            headers: {
              "Content-Type": "application/json",
            },
            body: JSON.stringify({ text }),
          });
        }
        
        if (!res.ok) {
          toast.error(`Failed to process ${isImage ? 'image' : 'text'} file.`);
          setImageOrText(false);
          return;
        }

        const data = (await res.json()) as IImageSearchResponse;
        setBooks(data.results);
        setTotal(data.results.length);
        setLimit(data.results.length);
        setOffset(0);
        setImageOrText(true);
      } catch (err) {
        toast.error("Failed to process file.");
        setError(err instanceof Error ? err.message : "Error");
        setBooks([]);
      } finally {
        setIsLoading(false);
      }
    },
    [setImageOrText]
  );

  // useEffect(() => {
  //   fetchBooks();
  // }, [fetchBooks]);

  useEffect(() => {
    if (imageOrText) return;
    fetchBooks(bookLimit, 0, query);
  }, [query, imageOrText, fetchBooks]);

  const goToPage = useCallback(
    (page: number) => {
      const newOffset = (page - 1) * limit;
      fetchBooks(limit, newOffset, query);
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

  const value = useMemo<SearchContextProps>(
    () => ({
      query,
      setQuery,
      books,
      total,
      limit,
      offset,
      fetchBooks,
      isLoading,
      error,
      currentPage,
      totalPages,
      nextPage,
      prevPage,
      imageOrText,
      setImageOrText,
      fetchBooksByFile,
      searchType,
      uploadedDocTitle,
    }),
    [
      query,
      books,
      total,
      limit,
      offset,
      currentPage,
      totalPages,
      nextPage,
      prevPage,
      fetchBooks,
      isLoading,
      error,
      imageOrText,
      setImageOrText,
      fetchBooksByFile,
      searchType,
      uploadedDocTitle,
    ]
  );

  return (
    <SearchContext.Provider value={value}>{children}</SearchContext.Provider>
  );
}