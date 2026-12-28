import path from "node:path";
import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  poweredByHeader: false,
  // The Docker image runs a self-contained server; `next start` needs the default output.
  output: process.env.NEXT_OUTPUT === "standalone" ? "standalone" : undefined,
  // The SDK lives outside apps/web, so trace files from the repository root.
  outputFileTracingRoot: path.join(__dirname, "../.."),
};
export default nextConfig;
