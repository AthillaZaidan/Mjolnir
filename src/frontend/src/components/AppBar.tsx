import { useLocation } from "react-router";
import { useSearch } from "../hooks/useSearch";
import { ImageUp, FileUp, Search, Menu, X, Upload, ChevronDown } from "lucide-react";
import { useEffect, useState, useRef } from "react";

const menu = [{ label: "Home" }, { label: "Catalog" }, { label: "About" }];

export default function AppBar() {
  const { query, setQuery, fetchBooksByFile, setImageOrText } = useSearch();
  const { pathname } = useLocation();
  const isHome = pathname === "/";
  const [uploadFile, setUploadFile] = useState<File | null>(null);
  const [isMenuOpen, setIsMenuOpen] = useState(false);
  const [isUploadDropdownOpen, setIsUploadDropdownOpen] = useState(false);
  const uploadDropdownRef = useRef<HTMLDivElement>(null);
  const imageInputRef = useRef<HTMLInputElement>(null);
  const docInputRef = useRef<HTMLInputElement>(null);

  const handleSlide = (i: number) => {
    window.dispatchEvent(new CustomEvent("slides", { detail: i }));
    setIsMenuOpen(false);
  };

  useEffect(() => {
    if (!uploadFile) return;
    fetchBooksByFile(uploadFile).finally(() => {
      setUploadFile(null);
    });
  }, [uploadFile, fetchBooksByFile]);

  // Close upload dropdown when clicking outside
  useEffect(() => {
    function handleClickOutside(event: MouseEvent) {
      if (uploadDropdownRef.current && !uploadDropdownRef.current.contains(event.target as Node)) {
        setIsUploadDropdownOpen(false);
      }
    }
    document.addEventListener("mousedown", handleClickOutside);
    return () => document.removeEventListener("mousedown", handleClickOutside);
  }, []);

  const handleFileUpload = (file: File | null) => {
    if (!file) return;
    setUploadFile(file);
    setIsUploadDropdownOpen(false);
    handleSlide(1);
  };

  return (
    <>
      <div className="fixed top-0 z-50 flex h-16 w-full items-center justify-between gap-4 px-4 bg-gray-900">
        <a href="/">
          <img
            src="/mascot.png"
            alt="Mjolnir"
            className="h-12 w-12 max-md:hidden"
            />
          </a>

        {isHome && (
          <div className="flex fixed left-1/2 top-2 z-20 w-full max-w-sm -translate-x-1/2 lg:max-w-md xl:max-w-lg gap-2 items-center px-2">
            
            {/* Desktop: Tombol Upload Gambar & Dokumen terpisah */}
            <div className="hidden sm:flex items-center gap-1">
              {/* Upload Image Button */}
              <label 
                className="inline-flex items-center cursor-pointer p-2 hover:bg-white/10 rounded-lg transition"
                title="Upload Gambar"
              >
                <input
                  type="file"
                  accept="image/jpeg, image/png, image/jpg"
                  className="sr-only"
                  onChange={(e) => {
                    handleFileUpload(e.target.files?.[0] ?? null);
                    e.target.value = "";
                  }}
                />
                <ImageUp className="h-5 w-5" />
              </label>

              {/* Upload Document Button */}
              <label 
                className="inline-flex items-center cursor-pointer p-2 hover:bg-white/10 rounded-lg transition"
                title="Upload Dokumen"
              >
                <input
                  type="file"
                  accept="text/plain, .txt"
                  className="sr-only"
                  onChange={(e) => {
                    handleFileUpload(e.target.files?.[0] ?? null);
                    e.target.value = "";
                  }}
                />
                <FileUp className="h-5 w-5" />
              </label>
            </div>

            {/* Mobile: Dropdown Upload */}
            <div className="relative sm:hidden" ref={uploadDropdownRef}>
              <button
                onClick={() => setIsUploadDropdownOpen(!isUploadDropdownOpen)}
                className={`
                  flex items-center gap-1 p-2 rounded-lg transition
                  ${isUploadDropdownOpen ? 'bg-white/20' : 'hover:bg-white/10'}
                `}
                aria-label="Upload options"
              >
                <Upload className="h-5 w-5" />
                <ChevronDown 
                  className={`h-3 w-3 transition-transform duration-200 ${isUploadDropdownOpen ? 'rotate-180' : ''}`}
                />
              </button>

              {/* Dropdown Menu */}
              {isUploadDropdownOpen && (
                <div className="absolute left-0 top-full mt-2 w-56 bg-gray-800 border border-gray-700 rounded-xl shadow-xl shadow-black/50 overflow-hidden z-50 animate-in fade-in slide-in-from-top-2 duration-200">
                  {/* Upload Image Option */}
                  <button
                    onClick={() => imageInputRef.current?.click()}
                    className="w-full flex items-center gap-3 px-4 py-3 hover:bg-gray-700/70 transition-colors text-left"
                  >
                    <div className="p-2 rounded-lg bg-white/10">
                      <ImageUp className="h-4 w-4" />
                    </div>
                    <div>
                      <p className="text-sm font-medium text-gray-200">Upload Cover</p>
                      <p className="text-xs text-gray-500">Search by Cover</p>
                    </div>
                  </button>

                  {/* Upload Document Option */}
                  <button
                    onClick={() => docInputRef.current?.click()}
                    className="w-full flex items-center gap-3 px-4 py-3 hover:bg-gray-700/70 transition-colors text-left"
                  >
                    <div className="p-2 rounded-lg bg-white/10">
                      <FileUp className="h-4 w-4" />
                    </div>
                    <div>
                      <p className="text-sm font-medium text-gray-200">Upload Book Content</p>
                      <p className="text-xs text-gray-500">Search by Content</p>
                    </div>
                  </button>

                  {/* Hidden File Inputs */}
                  <input
                    ref={imageInputRef}
                    type="file"
                    accept="image/jpeg, image/png, image/jpg"
                    className="hidden"
                    onChange={(e) => {
                      handleFileUpload(e.target.files?.[0] ?? null);
                      e.target.value = "";
                    }}
                  />
                  <input
                    ref={docInputRef}
                    type="file"
                    accept="text/plain, .txt"
                    className="hidden"
                    onChange={(e) => {
                      handleFileUpload(e.target.files?.[0] ?? null);
                      e.target.value = "";
                    }}
                  />
                </div>
              )}
            </div>

            {/* Search Input */}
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

            {/* Mobile Menu Button */}
            <button
              onClick={() => setIsMenuOpen(!isMenuOpen)}
              className="lg:hidden p-2 text-white transition active:scale-95 hover:opacity-60"
              aria-label="Toggle menu"
            >
              {isMenuOpen ? <X className="h-6 w-6" /> : <Menu className="h-6 w-6" />}
            </button>
          </div>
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
            {isMenuOpen ? <X className="h-6 w-6" /> : <Menu className="h-6 w-6" />}
          </button>
        )}
      </div>

      {/* Mobile Menu Popup */}
      <div
        className={`fixed inset-0 z-40 lg:hidden transition-all duration-300 ease-out ${
          isMenuOpen 
            ? 'opacity-100 pointer-events-auto' 
            : 'opacity-0 pointer-events-none'
        }`}
        onClick={() => setIsMenuOpen(false)}
      >
        {/* Backdrop */}
        <div className={`absolute inset-0 bg-black/50 backdrop-blur-sm transition-opacity duration-300 ${
          isMenuOpen ? 'opacity-100' : 'opacity-0'
        }`} />
        
        {/* Sidebar */}
        <div
          className={`fixed right-0 top-0 h-full w-64 bg-gray-900 shadow-xl transition-transform duration-300 ease-out ${
            isMenuOpen ? 'translate-x-0' : 'translate-x-full'
          }`}
          onClick={(e) => e.stopPropagation()}
        >
          {/* Close Button */}
          <button
            onClick={() => setIsMenuOpen(false)}
            className="absolute top-4 right-4 p-2 text-white hover:bg-white/10 rounded-lg transition-colors"
            aria-label="Close menu"
          >
            <X className="h-6 w-6" />
          </button>

          <div className="flex flex-col gap-1 pt-20 px-4">
            {!!isHome &&
              menu.map((item, i) => (
                <button
                  key={i}
                  type="button"
                  onClick={() => handleSlide(i)}
                  className={`px-4 py-3 text-left text-sm font-semibold transition-all duration-200 hover:bg-white/10 rounded-lg transform ${
                    isMenuOpen 
                      ? 'translate-x-0 opacity-100' 
                      : 'translate-x-8 opacity-0'
                  }`}
                  style={{ transitionDelay: isMenuOpen ? `${(i + 1) * 75}ms` : '0ms' }}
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
                  className={`px-4 py-3 text-left text-sm font-semibold transition-all duration-200 hover:bg-white/10 rounded-lg block transform ${
                    isMenuOpen 
                      ? 'translate-x-0 opacity-100' 
                      : 'translate-x-8 opacity-0'
                  }`}
                  style={{ transitionDelay: isMenuOpen ? `${(i + 1) * 75}ms` : '0ms' }}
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