import { rename, rmdir } from "node:fs/promises";
import { defineConfig } from "astro/config";

// Astro writes only the English error page as 404.html. This gives the Spanish one the same kind of address.
const spanishErrorPage = {
  name: "spanish-error-page",
  hooks: {
    "astro:build:done": async ({ dir }) => {
      await rename(new URL("es/404/index.html", dir), new URL("es/404.html", dir));
      await rmdir(new URL("es/404/", dir));
    },
  },
};

export default defineConfig({ integrations: [spanishErrorPage] });
