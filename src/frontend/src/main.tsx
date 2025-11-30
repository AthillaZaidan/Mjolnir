import { createRoot } from "react-dom/client";
import "./style.css";
import {
  createBrowserRouter,
  Navigate,
  Outlet,
  RouterProvider,
} from "react-router";
import { StrictMode } from "react";
import AppBar from "./components/AppBar";
import Slides from "./pages/Slides";
import GlassSlices from "./components/Glassmorphism";
import { SearchProvider } from "./hooks/SearchProvider";
import Book from "./pages/Book";
import { Toaster } from "sonner";

export function Layout() {
  return (
    <main className="relative">
      <Toaster />
      <AppBar />
      <GlassSlices />
      <Outlet />
    </main>
  );
}

const router = createBrowserRouter([
  {
    element: <Layout />,
    path: "/",
    errorElement: <Navigate to={"/"} replace />,
    children: [
      {
        path: "/",
        element: <Slides />,
      },
      {
        path: "/books/:id",
        element: <Book />,
      },
    ],
  },
]);

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <SearchProvider>
      <RouterProvider router={router} />
    </SearchProvider>
  </StrictMode>
);
