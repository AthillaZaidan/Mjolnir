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
  const { query, books, isLoading, error, imageOrText } = useSearch();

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
    <div className="mx-auto overflow-y-scroll min-h-svh hide-scrollbar px-4 py-8 max-w-[90svw] lg:max-w-[80svw]">
      <div className="mb-4 flex items-baseline justify-between mt-16">
        <h1>Catalog</h1>
      </div>
      {!imageOrText && (
        <>
          {query && (
            <p className="py-4">
              Kata kunci: <span className="font-semibold">{query}</span>
            </p>
          )}
          {error && (
            <p className="text-red-500">
              Gagal memuat katalog:{" "}
              <span className="font-semibold">{error}</span>
            </p>
          )}
          {isLoading && (
            <p className="text-sm text-muted py-2">Memuat katalog...</p>
          )}
          {matchingBooks.length === 0 && (
            <p className="mt-6 text">
              Tidak ada buku yang cocok dengan pencarian.
            </p>
          )}
          <div className="grid grid-cols-2 md:grid-cols-4 lg:grid-cols-6 gap-8 max-w-[80svw] min-h-svh mx-auto">
            {matchingBooks.map((book, i) => (
              <Link
                to={`/books/${book.id}`}
                key={i}
                className="p-4 bg-glass flex h-auto flex-col-reverse gap-3 max-w-[80svw] sm:flex-col sm:aspect-4/5"
              >
                <img
                  src={`${import.meta.env.VITE_API_URL}/data/${book.cover}`}
                  className="w-full flex-1 rounded-md object-cover"
                />
                <div className="flex items-center text-center overflow-hidden min-h-0 sm:mt-auto sm:min-h-20 lg:min-h-24">
                  <p className="text-lg w-full lg:text-xl line-clamp-2 lg:line-clamp-3 text-wrap wrap-break-word text-center font-semibold">
                    {book.title}
                  </p>
                </div>
              </Link>
            ))}
            {matchingBooks.length > 0 && !imageOrText && <Pagination />}
          </div>
        </>
      )}
      {!!imageOrText && (
        <div className="grid grid-cols-2 md:grid-cols-4 lg:grid-cols-6 gap-8 max-w-[80svw] min-h-svh mx-auto">
          {books.map((book, i) => (
            <Link
              to={`/books/${book.id}`}
              key={i}
              className="p-4 bg-glass flex h-auto flex-col-reverse gap-3 max-w-[80svw] sm:flex-col sm:aspect-4/5"
            >
              <img
                src={`${import.meta.env.VITE_API_URL}/data/${book.cover}`}
                className="w-full flex-1 rounded-md object-cover"
              />
              <div className="flex items-center text-center overflow-hidden min-h-0 sm:mt-auto sm:min-h-20 lg:min-h-24">
                <p className="text-lg w-full lg:text-xl line-clamp-2 lg:line-clamp-3 text-wrap wrap-break-word text-center font-semibold">
                  {book.title}
                </p>
              </div>
            </Link>
          ))}
        </div>
      )}
    </div>
  );
}
