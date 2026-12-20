import { env } from "./env";

const API_PATH = "/api";

export const appConfig = {
  app: {
    env: env.NODE_ENV,
    url: env.NEXT_PUBLIC_APP_URL,
    isProd: env.NODE_ENV === "production",
  },
  auth: {
    jwtSecret: new TextEncoder().encode(env.JWT_SECRET),
    accessTokenKey: "access_token",
  },
  services: {
    authUrl: env.AUTH_API_URL + API_PATH,
    taskUrl: env.API_URL + API_PATH,
  },
} as const;
