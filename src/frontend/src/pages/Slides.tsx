import { useEffect, useState } from "react";
import Home from "./Home";
import Catalog from "./Catalog";
import About from "./About";

const slides = [
  { key: "home", page: <Home /> },
  { key: "catalog", page: <Catalog /> },
  { key: "about", page: <About /> },
];

export default function Slides() {
  const [current, setCurrent] = useState(0);
  const totalSlides = slides.length;

  useEffect(() => {
    const targetSlide = (event: Event) => {
      const index = (event as CustomEvent<number>).detail;
      const target = Math.min(Math.max(0, index), Math.max(totalSlides - 1, 0));
      setCurrent(target);
    };

    window.addEventListener("slides", targetSlide);
    return () => window.removeEventListener("slides", targetSlide);
  }, [totalSlides]);

  return (
    <div className="relative w-screen overflow-x-hidden">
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
