import { redirect } from "next/navigation";

export async function handleApiResponse<T>(
  apiCall: Promise<{ data?: T; error?: unknown; response?: Response }>,
) {
  const result = await apiCall;

  if (result.response?.status === 401) {
    redirect("/auth/login");
  }

  return result;
}
