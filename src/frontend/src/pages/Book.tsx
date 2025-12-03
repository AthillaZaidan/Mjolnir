import { useEffect, useState } from "react";
import { Link, useParams } from "react-router";
import { motion } from "framer-motion";

export interface IRecommendation {
  id: string;
  title: string;
  cover: string;
  txt: string;
  scores: number;
}

interface Book {
  id: string;
  title: string;
  cover: string;
  txt: string;
}

export default function Book() {
  const { id } = useParams<{ id: string }>();
  // const { books, fetchBooks, limit, offset, query } = useSearch();
  const [text, setText] = useState("");
  const [recommendation, setRecommendation] = useState<IRecommendation[]>([]);
  const [book, setBook] = useState<Book>();

  useEffect(() => {
    if (!book?.txt) return;
    setText("");
    const fetchText = async () => {
      const res = await fetch(
        `${import.meta.env.VITE_API_URL}/data/${book?.txt}`
      );

      const text = await res.text();
      setText(text);
    };
    fetchText();
    // if (!books.length) fetchBooks(limit, offset, query);
  }, [book?.txt]);

  useEffect(() => {
    if (!id) return;
    const fetchRecommendation = async () => {
      const res = await fetch(`${import.meta.env.VITE_API_URL}/books/${id}`);

      const data: { status: string; book: Book; results: IRecommendation[] } =
        await res.json();
      setRecommendation(data.results);
      setBook(data.book);
    };
    fetchRecommendation();
  }, [id]);

  return (
    <div className="h-svh mx-auto hide-scrollbar">
      <div className="h-16"></div>
      <p className="text-start px-6 mt-8 font-semibold text-3xl sm:text-4xl md:text-5xl">
        {book?.title}
      </p>
      <div className="grid grid-cols-6 max-md:grid-cols-1 p-6 gap-6">
        <div className="md:col-span-2 p-6 bg-glass md:max-h-[77svh] aspect-2/3 flex flex-col gap-6">
          <img
            src={`${import.meta.env.VITE_API_URL}/data/${book?.cover}`}
            className="aspect-2/3 h-full w-auto rounded-md object-cover"
          />
        </div>
        <div className="md:col-span-4 p-6 h-[77svh] bg-slate-200 rounded-xl text-black text-xs md:text-sm">
          <p className="font-semibold text-3xl mb-6">Content</p>
          <p className="overflow-y-auto h-[calc(100%-4rem)] text-wrap wrap-break-word whitespace-pre-wrap">
            {text ? text : "Loading text..."}
          </p>
        </div>
        <div className="col-span-full text-start">
          <h3 className="my-12 font-semibold text-2xl mb-6">
            You might also like
          </h3>
          <div className="grid grid-cols-1 md:grid-cols-3 text-center lg:grid-cols-5 gap-8 justify-center w-fit mx-auto">
            {recommendation.map((book, i) => (
              <motion.div
                key={i}
                initial={{ opacity: 0, y: 20 }}
                animate={{ opacity: 1, y: 0 }}
                transition={{ duration: 0.4, delay: i * 0.1 }}
                whileHover={{ scale: 1.05 }}
                whileTap={{ scale: 0.95 }}
              >
                <Link
                  to={`/books/${book.id}`}
                  className="p-4 bg-glass flex h-auto flex-col-reverse gap-3 max-w-56 lg:max-w-96 sm:flex-col sm:aspect-4/5 block"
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
        </div>
      </div>
    </div>
  ); 
}
