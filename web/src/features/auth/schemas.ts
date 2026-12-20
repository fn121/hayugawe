import * as z from "zod";

const passwordSchema = z
  .string()
  .min(8, "Password must be at least 8 characters")
  .max(32, "Password must be at most 32 characters");

const loginPasswordSchema = z.string();

export const registerSchema = z
  .object({
    email: z.email("Invalid email address"),
    password: passwordSchema,
    confirm_password: passwordSchema,
  })
  .refine((data) => data.password === data.confirm_password, {
    message: "Passwords do not match",
    path: ["confirm_password"], // Error akan muncul di fieldErrors.confirm_password
  });

export type RegisterInput = z.infer<typeof registerSchema>;

export type RegisterActionState = {
  success?: boolean;
  message?: string;
  fieldErrors?: {
    email?: string[];
    password?: string[];
    confirm_password?: string[];
  };
};

export const loginSchema = z.object({
  email: z.email("Invalid email address"),
  password: loginPasswordSchema,
});

export type LoginInput = z.infer<typeof loginSchema>;

export type LoginActionState = {
  success?: boolean;
  message?: string;
  fieldErrors?: {
    email?: string[];
    password?: string[];
  };
};
