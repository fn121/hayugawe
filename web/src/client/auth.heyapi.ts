// import type { CreateClientConfig } from "./client/client.gen";

import { CreateClientConfig } from "./auth/client";

export const createClientConfig: CreateClientConfig = (config) => ({
  ...config,
  baseUrl: "http://localhost:8081/api",
});
