import { client as authClient } from "@/client/auth/client.gen";
import { client as taskClient } from "@/client/task/client.gen";
import { cookies } from "next/headers";

// update api clients to set baseUrl for each client
export function initApiClients() {
  // set client urls
  authClient.setConfig({
    baseUrl: process.env.AUTH_API_URL,
  });

  authClient.interceptors.request.use(async (request) => {
    const cookieStore = await cookies();
    const token = cookieStore.get("access_token")?.value;

    if (token) {
      request.headers.set("Authorization", `Bearer ${token}`);
    }

    return request;
  });

  taskClient.setConfig({
    baseUrl: process.env.API_URL,
  });

  taskClient.interceptors.request.use(async (request) => {
    const cookieStore = await cookies();
    const token = cookieStore.get("access_token")?.value;

    if (token) {
      request.headers.set("Authorization", `Bearer ${token}`);
    }

    return request;
  });
}
