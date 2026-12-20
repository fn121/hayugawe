// openapi-ts.config.ts
const config = [
  // auth
  {
    input: "../api/auth/openapi/openapi.yaml",
    output: "./src/client/auth",
    plugins: [
      {
        name: "@hey-api/client-next",
        runtimeConfigPath: "./src/client/auth.heyapi",
      },
    ],
  },
  // task
  {
    input: "../api/task/openapi/openapi.yaml",
    output: "./src/client/task",
    plugins: [
      {
        name: "@hey-api/client-next",
        runtimeConfigPath: "./src/client/task.heyapi",
      },
    ],
  },
];

export default config;
