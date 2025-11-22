import { createRoot } from "react-dom/client";
import "./style.css";
import { createBrowserRouter, Outlet, RouterProvider } from "react-router";
import { StrictMode } from "react";
import AppBar from "./components/AppBar";
import Home from "./pages/home";

function Layout() {
  return (
    <section className="pt-16">
      <Outlet />
    </section>
  );
}

const router = createBrowserRouter([
  {
    element: <Layout />,
    path: "/",
    children: [
      {
        path: "/",
        element: <Home />,
      },
      { path: "/hello", element: <div>Hello</div> },
    ],
  },
]);

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <AppBar />
    <RouterProvider router={router} />
  </StrictMode>
);
