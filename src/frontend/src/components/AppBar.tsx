import { useLocation } from "react-router";
import { useSearch } from "../hooks/useSearch";
import { ImageUp, Search, Menu, X } from "lucide-react";
import { useEffect, useState } from "react";

const menu = [{ label: "Home" }, { label: "Catalog" }, { label: "About" }];

export default function AppBar() {
  const { query, setQuery, fetchBooksByImage, setImageOrText } = useSearch();
  const { pathname } = useLocation();
  const isHome = pathname === "/";
  const [imageFile, setImageFile] = useState<File | null>(null);
  const [isMenuOpen, setIsMenuOpen] = useState(false);

  const handleSlide = (i: number) => {
    window.dispatchEvent(new CustomEvent("slides", { detail: i }));
    setIsMenuOpen(false);
  };

  useEffect(() => {
    if (!imageFile) return;
    fetchBooksByImage(imageFile).finally(() => {
      setImageFile(null);
    });
  }, [imageFile, fetchBooksByImage]);

  return (
    <>
      <div className="fixed top-0 z-50 flex h-16 w-full items-center justify-between gap-4 px-4 bg-gray-900">
        <a href="/">
          <img
            src="/mascot.png"
            alt="Mjolnir"
            className={`h-12 w-12 ${!!isHome ? "max-md:hidden" : ""}`}
          />
        </a>

        {isHome && (
          <>
            <div className="flex fixed left-1/2 top-2 z-20 w-full max-w-md -translate-x-1/2 lg:max-w-md gap-3 items-center">
              <label className="inline-flex items-center cursor-pointer p-2 hover:opacity-60 transition">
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
              <div className="pointer-events-auto flex-1">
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
            </div>
            <button
              onClick={() => setIsMenuOpen(!isMenuOpen)}
              className="lg:hidden p-2 text-white transition active:scale-95 hover:opacity-60"
              aria-label="Toggle menu"
            >
              {isMenuOpen ? (
                <X className="h-6 w-6" />
              ) : (
                <Menu className="h-6 w-6" />
              )}
            </button>
          </>
        )}

        {/* Desktop Menu */}
        <ul className="hidden lg:flex items-center gap-2">
          {!!isHome &&
            menu.map((item, i) => (
              <li key={i}>
                <button
                  type="button"
                  onClick={() => handleSlide(i)}
                  className="px-4 py-2 text-sm font-semibold transition active:scale-95 hover:cursor-pointer hover:opacity-60"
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

        {/* Mobile Burger Menu - Non-home pages */}
        {!isHome && (
          <button
            onClick={() => setIsMenuOpen(!isMenuOpen)}
            className="lg:hidden p-2 text-white transition active:scale-95 hover:opacity-60"
            aria-label="Toggle menu"
          >
            {isMenuOpen ? (
              <X className="h-6 w-6" />
            ) : (
              <Menu className="h-6 w-6" />
            )}
          </button>
        )}
      </div>

      {/* Mobile Menu Popup */}

      <div
        className={`fixed inset-0 z-40 backdrop-blur-xs lg:hidden ${
          isMenuOpen ? "translate-x-0" : "translate-x-full"
        } transition duration-300`}
        onClick={() => setIsMenuOpen(false)}
      >
        <div
          className="fixed right-0 top-0 h-full w-64 bg-gray-900 shadow-xl transform transition-transform duration-300"
          onClick={(e) => e.stopPropagation()}
        >
          <div className="flex flex-col gap-2 pt-20 px-4">
            {!!isHome &&
              menu.map((item, i) => (
                <button
                  key={i}
                  type="button"
                  onClick={() => handleSlide(i)}
                  className="px-4 py-3 text-left text-sm font-semibold transition active:scale-95 hover:bg-white/10 rounded-lg"
                >
                  {item.label}
                </button>
              ))}
            {!isHome &&
              menu.map((item, i) => (
                <a
                  key={i}
                  onClick={() => {
                    localStorage.setItem("current-slide", i.toString());
                    setIsMenuOpen(false);
                  }}
                  href="/"
                  className="px-4 py-3 text-left text-sm font-semibold transition active:scale-95 hover:bg-white/10 rounded-lg block"
                >
                  {item.label}
                </a>
              ))}
          </div>
        </div>
      </div>
    </>
  );
}
