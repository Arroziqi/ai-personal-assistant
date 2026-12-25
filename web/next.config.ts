import type { NextConfig } from "next";

// Set by `npm run build:pages`: a static, demo-only site served under this path (GitHub Pages).
const pagesBasePath = process.env.PAGES_BASE_PATH;

const nextConfig: NextConfig = pagesBasePath
  ? {
      output: "export",
      basePath: pagesBasePath,
      // Writes /app/notes/index.html, so a refresh on any page finds its file.
      trailingSlash: true,
      images: { unoptimized: true },
    }
  : {
      // A demo-only deployment has no backend, so signing in cannot work there.
      // A static export has no server for this; DemoOnlyRedirect covers it there.
      async redirects() {
        if (process.env.NEXT_PUBLIC_DEMO_ONLY !== "true") return [];
        return ["/login", "/register"].map((source) => ({ source, destination: "/demo", permanent: false }));
      },
    };

export default nextConfig;
