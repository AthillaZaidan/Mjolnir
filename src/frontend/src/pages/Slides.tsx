import { useEffect, useState } from "react";
import Home from "./home";
import Catalog from "./Catalog";
import About from "./About";

const slides = [
  { key: "home", page: <Home /> },
  { key: "catalog", page: <Catalog /> },
  { key: "about", page: <About /> },
];

const storageKey = "current-slide";

export default function Slides() {
  const totalSlides = slides.length;
  const [current, setCurrent] = useState(() => {
    if (typeof window === "undefined") return 0;
    const saved = Number(localStorage.getItem(storageKey));
    if (Number.isNaN(saved)) return 0; // belum pernah ngesave ke local storage
    return saved;
  });

  useEffect(() => {
    const targetSlide = (event: Event) => {
      const index = (event as CustomEvent<number>).detail;
      setCurrent(index);
    };

    window.addEventListener("slides", targetSlide);
    return () => window.removeEventListener("slides", targetSlide);
  }, [totalSlides]);

  useEffect(() => {
    localStorage.setItem(storageKey, String(current)); // persist index tab active ke local storage
  }, [current]);

  return (
    <div className="relative w-screen overflow-hidden">
      <div
        className="flex h-full transition-transform duration-1500 ease-in-out"
        style={{ transform: `translateX(-${current * 100}vw)` }}
      >
        {slides.map((slide) => (
          <section
            key={slide.key}
            className="w-screen shrink-0 pt-16 min-h-svh"
          >
            {slide.page}
          </section>
        ))}
      </div>
    </div>
  );
}
