// openapi-ts.config.ts
import { defineConfig } from "@hey-api/openapi-ts";

const config = [
  // auth
  defineConfig({
    input: "../api/auth/openapi/openapi.yaml",
    output: "./src/client/auth",
    plugins: [
      {
        name: "@hey-api/client-next",
        runtimeConfigPath: "./src/client/auth.heyapi.ts",
      },
    ],
  }),
];

export default config;
