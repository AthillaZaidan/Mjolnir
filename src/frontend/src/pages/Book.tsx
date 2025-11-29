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
    <div className="h-svh mx-auto hide-scrollbar">
      <div className="h-16"></div>
      <div className="grid grid-cols-6 max-md:grid-cols-1 p-6 gap-6">
        <div className="md:col-span-2 p-6 bg-glass md:h-[85svh] flex flex-col gap-6">
          <div className="flex-1 min-h-0 flex items-center justify-center overflow-hidden">
            <img
              src={`${import.meta.env.VITE_API_URL}/data/${book?.cover}`}
              className="aspect-2/3 h-full w-auto rounded-md object-cover"
            />
          </div>
          <p className="text-center font-semibold text-2xl">{book?.title}</p>
        </div>
        <div className="md:col-span-4 p-6 overflow-y-auto h-[85svh] bg-slate-200 rounded-xl text-black text-xs md:text-sm">
          <p className="font-semibold text-3xl mb-6">Content</p>
          <pre className="w-fit">{text ? text : "Loading text..."}</pre>
        </div>
      </div>
    </div>
  );
}
