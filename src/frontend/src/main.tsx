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

export function Layout() {
  return (
    <main className="relative">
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
    ],
  },
]);

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <SearchProvider>
      <AppBar />
      <RouterProvider router={router} />
    </SearchProvider>
  </StrictMode>
);
