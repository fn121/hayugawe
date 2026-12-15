import { client as authClient } from "@/client/auth/client.gen";

// update api clients to set baseUrl for each client
export function initApiClients() {
  // set client urls
  authClient.setConfig({
    baseUrl: process.env.AUTH_API_URL,
  });
}
