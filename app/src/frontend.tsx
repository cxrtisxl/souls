/**
 * This file is the entry point for the React app, it sets up the root
 * element and renders the App component to the DOM.
 *
 * It is included in `src/index.html`.
 */

import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { ThemeProvider } from "./theme";
import { BrowserRouter } from "react-router";

import { RouterProvider } from "react-router/dom";
import { router } from "./router";
import "./index.css";
import { App } from "./components/App";

const elem = document.getElementById("root")!;
const app = (
  <StrictMode>
    <App>
      <ThemeProvider>
        <RouterProvider router={router} />
      </ThemeProvider>
    </App>
  </StrictMode>
);

(import.meta.hot.data.root ??= createRoot(elem)).render(app);
