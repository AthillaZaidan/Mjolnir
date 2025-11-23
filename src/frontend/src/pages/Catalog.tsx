import { useMemo } from "react";
import { useSearch } from "../hooks/useSearch";

interface IBook {
  title: string;
  cover: string;
  txt: string;
}

const books: IBook[] = [
  {
    title: "IZINNNN",
    cover:
      "https://i.pinimg.com/736x/b7/73/27/b77327bb3e150b2d21e5a3a4acf2dbcb.jpg",
    txt: "halo mok",
  },
  {
    title: "IZINNNN1",
    cover:
      "https://i.pinimg.com/736x/b7/73/27/b77327bb3e150b2d21e5a3a4acf2dbcb.jpg",
    txt: "halo mok",
  },
  {
    title: "IZINNNN2",
    cover:
      "https://i.pinimg.com/736x/b7/73/27/b77327bb3e150b2d21e5a3a4acf2dbcb.jpg",
    txt: "halo mok",
  },
  {
    title: "IZINNNN3",
    cover:
      "https://i.pinimg.com/736x/b7/73/27/b77327bb3e150b2d21e5a3a4acf2dbcb.jpg",
    txt: "halo mok",
  },
  {
    title: "IZINNNN4",
    cover:
      "https://i.pinimg.com/736x/b7/73/27/b77327bb3e150b2d21e5a3a4acf2dbcb.jpg",
    txt: "halo mok",
  },
];

export default function Catalog() {
  const { query } = useSearch();
  const matchingBooks = useMemo(() => {
    const clean = query.trim().toLowerCase();
    if (!clean) return books;
    return books.filter(({ title, txt }) => {
      return (
        title.toLowerCase().includes(clean) || txt.toLowerCase().includes(clean)
      );
    });
  }, [query]);

  return (
    <div className="mx-auto max-w-5xl px-4 py-8">
      <div className="mb-4 flex items-baseline justify-between">
        <h1>Catalog</h1>
      </div>
      {query && (
        <p className="py-4">
          Mencari: <span className="font-semibold">{query}</span>
        </p>
      )}
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
        {matchingBooks.map((book) => (
          <div key={book.title} className="p-4 bg-glass min-h-64">
            <p className="text-3xl font-semibold">{book.title}</p>
            <p>
              {book.txt.length > 50
                ? book.txt.substring(0, 50) + "..."
                : book.txt}
            </p>
          </div>
        ))}
      </div>
      {matchingBooks.length === 0 && (
        <p className="mt-6 text">Tidak ada buku yang cocok dengan pencarian.</p>
      )}
    </div>
  );
}
