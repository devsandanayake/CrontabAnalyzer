import type { NextConfig } from "next";

// The Go API. Rewrites are resolved at build time, so set BACKEND_URL
// before `next build` (docker-compose passes it as a build argument).
const backendUrl = process.env.BACKEND_URL ?? "http://localhost:8080";

const nextConfig: NextConfig = {
  output: "standalone",
  cacheComponents: true,
  partialPrefetching: true,
  turbopack: {
    rules: {
      "*.css": {
        loaders: ["@tailwindcss/turbopack"],
        as: "*.css",
      },
    },
  },
  experimental: {
    // AI explanations can take longer than the 30 s default.
    proxyTimeout: 240_000,
  },
  async rewrites() {
    return [{ source: "/api/:path*", destination: `${backendUrl}/api/:path*` }];
  },
};

export default nextConfig;
