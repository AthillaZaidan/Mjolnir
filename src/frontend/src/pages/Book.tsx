import { useEffect, useMemo, useState } from "react";
import { useParams } from "react-router";
import { useSearch } from "../hooks/useSearch";

export default function Book() {
  const { id } = useParams<{ id: string }>();
  const { books, fetchBooks, limit, offset, query } = useSearch();
  const [text, setText] = useState("");

  useEffect(() => {
    const fetchText = async () => {
      const res = await fetch(
        `${import.meta.env.VITE_API_URL}/data/${book?.txt}`
      );

      const text = await res.text();
      setText(text);
    };
    fetchText();
    if (!books.length) fetchBooks(limit, offset, query);
  }, [books.length, fetchBooks, limit, offset, query]);

  const book = useMemo(() => books.find((b) => b.id === id), [books, id]);

  return (
    <div className="h-svh flex items-center justify-center mx-auto">
      <div className="h-[calc(100svh-15rem)] overflow-y-scroll lg:max-w-[80svw] max-w-[90svw] bg-white/80 text-black rounded-lg p-4">
        <pre>{text}</pre>
      </div>
    </div>
  );
}
