import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  // A demo-only deployment has no backend, so signing in cannot work there.
  async redirects() {
    if (process.env.NEXT_PUBLIC_DEMO_ONLY !== "true") return [];
    return ["/login", "/register"].map((source) => ({ source, destination: "/demo", permanent: false }));
  },
};

export default nextConfig;
