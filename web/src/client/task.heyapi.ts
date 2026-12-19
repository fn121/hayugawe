import { appConfig } from "@/config/config";
import { CreateClientConfig } from "./task/client.gen";

export const createClientConfig: CreateClientConfig = (config) => ({
  ...config,
  baseUrl: appConfig.services.taskUrl,
});
