import { useLocation } from "react-router";
import { useSearch } from "../hooks/useSearch";
import { ImageUp, Search } from "lucide-react";
import { useEffect, useState } from "react";

const menu = [{ label: "Home" }, { label: "Catalog" }, { label: "About" }];

export default function AppBar() {
  const { query, setQuery, fetchBooksByImage, setImageOrText } = useSearch();
  const { pathname } = useLocation();
  const isHome = pathname === "/";

  const handleSlide = (i: number) => {
    window.dispatchEvent(new CustomEvent("slides", { detail: i }));
  };

  const [imageFile, setImageFile] = useState<File | null>(null);

  useEffect(() => {
    if (!imageFile) return;
    fetchBooksByImage(imageFile).finally(() => {
      setImageFile(null);
    });
  }, [imageFile, fetchBooksByImage]);

  return (
    <div className="fixed top-0 z-50 flex h-16 w-full items-center justify-center md:justify-between gap-4 px-4 bg-gray-900">
      <img
        src="/mascot.png"
        alt="Mjolnir"
        className="h-12 w-12 max-md:hidden"
      />
      {/* <p className="max-md:hidden">Mjolnir</p> */}
      {isHome && (
        <div className="flex fixed left-1/2 top-2 z-20 w-full max-w-sm -translate-x-1/2 px-3 lg:max-w-md">
          <div className="pointer-events-auto w-full px-3">
            <div className="relative text-white">
              <div className="pointer-events-none absolute left-0 flex h-full items-center pl-3">
                <Search className="h-4 w-4" />
              </div>
              <input
                type="search"
                id="search"
                className="block w-full rounded-lg border border-white/20 bg-white/10 py-2.5 pl-10 pr-3 text-sm text-white placeholder:text-gray-300 shadow-sm focus:border-slate-800 focus:ring-2 focus:ring-slate-800 focus:outline-none"
                placeholder="Search"
                value={query}
                onChange={(event) => {
                  setQuery(event.target.value);
                  setImageOrText(false);
                  handleSlide(1);
                }}
              />
            </div>
          </div>
          <label className="inline-flex items-center gap-2 cursor-pointer">
            <input
              type="file"
              accept="image/jpeg, image/png"
              className="sr-only"
              onChange={(e) => {
                const file = e.target.files?.[0] ?? null;
                if (!file) return;
                setImageFile(file);
                e.target.value = "";
                handleSlide(1);
              }}
            />
            <ImageUp className="h-5 w-5" />
          </label>
        </div>
      )}

      <ul className={`flex items-center gap-2 ${isHome && "max-lg:hidden"}`}>
        {!!isHome &&
          menu.map((item, i) => (
            <li key={i}>
              <button
                type="button"
                onClick={() => handleSlide(i)}
                className="px-4 py-2 text-sm font-semibold transition active:scale-95 hover:cursor-pointer hover:opacity-60 "
              >
                {item.label}
              </button>
            </li>
          ))}
        {!isHome &&
          menu.map((item, i) => (
            <li key={i}>
              <a
                onClick={() => {
                  localStorage.setItem("current-slide", i.toString());
                }}
                href="/"
                className="px-4 py-2 text-sm font-semibold transition active:scale-95 hover:cursor-pointer hover:opacity-60"
              >
                {item.label}
              </a>
            </li>
          ))}
      </ul>
    </div>
  );
}
