import { appConfig } from "@/config/config";
import { CreateClientConfig } from "./auth/client.gen";

export const createClientConfig: CreateClientConfig = (config) => ({
  ...config,
  baseUrl: appConfig.services.authUrl,
});
