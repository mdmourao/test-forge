import { Container, getRandom } from "@cloudflare/containers";
import { env } from "cloudflare:workers";

const INSTANCE_COUNT = 2;

export class Backend extends Container {
  defaultPort = 8080;
  sleepAfter = "30m";

  // Pass database and app config as container environment variables
  // These are read from Worker secrets/vars set via `wrangler secret put` or wrangler.toml [vars]
  envVars = {
    DB_HOST: env.DB_HOST ?? "localhost",
    DB_PORT: env.DB_PORT ?? "5432",
    DB_USER: env.DB_USER ?? "testforge",
    DB_PASSWORD: env.DB_PASSWORD ?? "testforge",
    DB_NAME: env.DB_NAME ?? "testforge",
    DB_SSLMODE: env.DB_SSLMODE ?? "require",
    JWT_SECRET: env.JWT_SECRET ?? "change-me-in-production",
    JWT_EXPIRATION: env.JWT_EXPIRATION ?? "24h",
    UPLOAD_DIR: "/app/data/uploads",
    BUILD_DIR: "/app/data/builds",
    TEACHER_DIR: "/app/data/teachers",
    FRONTEND_URL: "*",
    WORKER_POOL_SIZE: "2",
    SERVER_PORT: "8080",
  };

  override onStart() {
    console.log("Backend container started");
  }

  override onStop() {
    console.log("Backend container stopped");
  }

  override onError(error: unknown) {
    console.error("Backend container error:", error);
  }
}

interface Env {
  BACKEND: DurableObjectNamespace;
  ASSETS: Fetcher;
}

export default {
  async fetch(request: Request, env: Env): Promise<Response> {
    const url = new URL(request.url);

    // Route /api/* and /health to the backend container
    if (url.pathname.startsWith("/api") || url.pathname === "/health") {
      const containerInstance = await getRandom(env.BACKEND, INSTANCE_COUNT);
      return containerInstance.fetch(request);
    }

    // Everything else goes to static assets (the React SPA)
    return env.ASSETS.fetch(request);
  },
};
