import { useMemo } from "react";
import { useSearch } from "../hooks/useSearch";
import { Link } from "react-router";
import { ChevronLeft, ChevronRight } from "lucide-react";
import { motion } from "framer-motion";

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
          of <span className="font-semibold">{total}</span>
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
            Page <span className="font-semibold">{currentPage}</span> of{" "}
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
  const { query, books, isLoading, imageOrText, fetchBooks, setQuery, searchType, uploadedDocTitle } =
    useSearch();

  const matchingBooks = useMemo(() => {
    const clean = query.trim().toLowerCase();
    if (!clean) return books;
    return books.filter((book: IBook) => {
      const { title, txt } = book;
      return (
        title.toLowerCase().indexOf(clean) !== -1 ||
        txt.toLowerCase().indexOf(clean) !== -1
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
            <button
              onClick={() => {
                setQuery("");
              }}
              className="bg-glass px-3 py-2 my-6 font-medium hover:scale-105 cursor-pointer transition"
            >
              Clear results
            </button>
          )}
          {query && (
            <p className="py-4">
              Keyword: <span className="font-semibold">{query}</span>
            </p>
          )}
          {isLoading && (
            <p className="text-sm text-muted py-2">Memuat katalog...</p>
          )}
          {matchingBooks.length === 0 && (
            <p className="mt-6 text">No books matched your keyword.</p>
          )}
          <div className="grid grid-cols-2 md:grid-cols-4 lg:grid-cols-6 gap-8 max-w-[80svw] min-h-svh mx-auto">
            {matchingBooks.map((book, i) => (
              <motion.div
                key={i}
                initial={{ opacity: 0, scale: 0.9 }}
                animate={{ opacity: 1, scale: 1 }}
                transition={{ duration: 0.3}}
                whileHover={{ scale: 1.05, y: -5 }}
                whileTap={{ scale: 0.95 }}
              >
                <Link
                  to={`/books/${book.id}`}
                  className="p-4 bg-glass flex h-auto flex-col-reverse gap-3 max-w-[80svw] sm:flex-col sm:aspect-4/5 block"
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
              </motion.div>
            ))}
            {matchingBooks.length > 0 && !imageOrText && <Pagination />}
          </div>
        </>
      )}
      {!!imageOrText && (
        <>
          <button
            onClick={() => {
              fetchBooks(12, 0, "");
            }}
            className="bg-glass px-3 py-2 my-6 font-medium hover:scale-105 cursor-pointer transition"
          >
            Clear results
          </button>
          {searchType === "document" && uploadedDocTitle && (
            <p className="text-lg text-gray-300 mb-4">
              Searching for: <span className="font-semibold text-white">"{uploadedDocTitle}"</span>
            </p>
          )}
          <p className="font-semibold text-3xl mb-12">Similar books</p>
          <div className="grid grid-cols-2 md:grid-cols-4 lg:grid-cols-5 gap-8 max-w-[80svw] min-h-svh w-fit mx-auto">
            {books.map((book, i) => (
              <motion.div
                key={i}
                initial={{ opacity: 0, scale: 0.9, }}
                animate={{ opacity: 1, scale: 1 }}
                transition={{ duration: 0.3, }}
                whileHover={{ scale: 1.05, y: -5 }}
                whileTap={{ scale: 0.95 }}
              >
                <Link
                  to={`/books/${book.id}`}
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
              </motion.div>
            ))}
          </div>
        </>
      )}
    </div>
  );
}
