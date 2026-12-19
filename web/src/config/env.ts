import { z } from "zod";

const serverSchema = z.object({
  NODE_ENV: z
    .enum(["development", "test", "production"])
    .default("development"),
  JWT_SECRET: z.string().min(1, "JWT_SECRET wajib diisi di .env"),
  AUTH_API_URL: z.url("AUTH_API_URL harus berupa URL valid"),
  API_URL: z.url("API_URL harus berupa URL valid"),
});

const clientSchema = z.object({
  NEXT_PUBLIC_APP_URL: z.string().url().default("http://localhost:3000"),
});

const isServer = typeof window === "undefined";
const skipValidation = process.env.SKIP_ENV_VALIDATION === "1";

const parsedClient = clientSchema.safeParse({
  NEXT_PUBLIC_APP_URL: process.env.NEXT_PUBLIC_APP_URL,
});

if (!parsedClient.success) {
  console.error(
    "Invalid client environment variables:",
    parsedClient.error.flatten().fieldErrors,
  );
  throw new Error("Invalid client environment variables");
}

let parsedServerData = {} as z.infer<typeof serverSchema>;

if (isServer) {
  if (skipValidation) {
    parsedServerData = process.env as unknown as z.infer<typeof serverSchema>;
  } else {
    const parsedServer = serverSchema.safeParse(process.env);
    if (!parsedServer.success) {
      console.error(
        "Invalid server environment variables:",
        parsedServer.error.flatten().fieldErrors,
      );
      throw new Error("Invalid server environment variables");
    }
    parsedServerData = parsedServer.data;
  }
}

export const env = {
  ...parsedClient.data,
  ...parsedServerData,
} as const;
