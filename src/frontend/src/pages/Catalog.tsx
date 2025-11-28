import { useMemo } from "react";
import { useSearch } from "../hooks/useSearch";
import { Link } from "react-router";
import { ChevronLeft, ChevronRight } from "lucide-react";

interface IBook {
  id: string;
  title: string;
  cover: string;
  txt: string;
}

export const Pagination = () => {
  const {
    currentPage,
    totalPages,
    total,
    limit,
    isLoading,
    nextPage,
    prevPage,
  } = useSearch();

  if (totalPages <= 1) {
    return null;
  }

  const startItem = (currentPage - 1) * limit + 1;
  const endItem = Math.min(currentPage * limit, total);

  return (
    <div className="flex flex-col sm:flex-row items-center justify-between gap-4 p-4 bg-glass rounded-lg mt-8 col-span-full">
      <div className="flex items-center gap-4">
        <div className="text-sm">
          <span className="font-semibold">
            {startItem}-{endItem}
          </span>{" "}
          dari <span className="font-semibold">{total}</span>
        </div>
      </div>

      <div className="flex items-center gap-2">
        <button
          onClick={prevPage}
          disabled={currentPage === 1 || isLoading}
          className="p-2 rounded-md disabled:opacity-50"
        >
          <ChevronLeft />
        </button>

        <div className="flex items-center gap-1 mx-2">
          <span className="text-sm">
            Halaman <span className="font-semibold">{currentPage}</span> dari{" "}
            <span className="font-semibold">{totalPages}</span>
          </span>
        </div>

        <button
          onClick={nextPage}
          disabled={currentPage === totalPages || isLoading}
          className="p-2 rounded-md disabled:opacity-50"
        >
          <ChevronRight />
        </button>
      </div>
    </div>
  );
};

export default function Catalog() {
  const { query, books, isLoading, error } = useSearch();

  const matchingBooks = useMemo(() => {
    const clean = query.trim().toLowerCase();
    if (!clean) return books;
    return books.filter((book: IBook) => {
      const { title, txt } = book;
      return (
        title.toLowerCase().includes(clean) || txt.toLowerCase().includes(clean)
      );
    });
  }, [query, books]);

  return (
    <div className="mx-auto overflow-y-scroll hide-scrollbar px-4 py-8 max-w-[90svw] lg:max-w-[80svw]">
      <div className="mb-4 flex items-baseline justify-between">
        <h1>Catalog</h1>
      </div>
      {query && (
        <p className="py-4">
          Kata kunci: <span className="font-semibold">{query}</span>
        </p>
      )}
      {error && (
        <p className="text-red-500">
          Gagal memuat katalog: <span className="font-semibold">{error}</span>
        </p>
      )}
      {isLoading && (
        <p className="text-sm text-muted py-2">Memuat katalog...</p>
      )}
      {matchingBooks.length === 0 && (
        <p className="mt-6 text">Tidak ada buku yang cocok dengan pencarian.</p>
      )}
      <div className="grid sm:grid-cols-2 lg:grid-cols-6 gap-8 max-w-[90svw] lg:max-w-[80svw] mx-auto">
        {matchingBooks.map((book, i) => (
          <Link
            to={`/books/${book.id}`}
            key={i}
            className="p-4 bg-glass aspect-4/5 flex flex-col max-w-[90svw]"
          >
            <img
              src={`${import.meta.env.VITE_API_URL}/data/${book.cover}`}
              className="flex-1 w-full object-cover rounded-md mb-3"
            />
            <div className="mt-auto min-h-20 lg:min-h-24 flex items-start overflow-hidden">
              <p className="text-lg lg:text-2xl font-medium line-clamp-3">
                {book.title}
              </p>
            </div>
          </Link>
        ))}
        {matchingBooks.length > 0 && <Pagination />}
      </div>
    </div>
  );
}
