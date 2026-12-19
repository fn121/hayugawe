import { client as authClient } from "@/client/auth/client.gen";
import { client as taskClient } from "@/client/task/client.gen";
import { appConfig } from "@/config/config";
import { clientNext } from "@hey-api/openapi-ts/plugins";
import { cookies } from "next/headers";

let isInitialized = false;

// update api clients to set baseUrl for each client
export function initApiClients() {
  if (isInitialized) return;

  configureClient(authClient, appConfig.services.authUrl);
  configureClient(taskClient, appConfig.services.taskUrl);

  isInitialized = true;
}

function configureClient(
  client: typeof clientNext,
  baseUrl: string | undefined,
) {
  client.setConfig({ baseUrl });
  client.interceptors.request.use(authInterceptor);
}

async function authInterceptor(request: Request) {
  const cookieStore = await cookies();
  const token = cookieStore.get("access_token")?.value;

  if (token) {
    request.headers.set("Authorization", `Bearer ${token}`);
  }
  return request;
}
