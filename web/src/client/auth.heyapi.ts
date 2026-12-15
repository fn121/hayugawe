import { CreateClientConfig } from "./auth/client.gen";

export const createClientConfig: CreateClientConfig = (config) => ({
  ...config,
  baseUrl: "http://localhost:8081/api",
});
