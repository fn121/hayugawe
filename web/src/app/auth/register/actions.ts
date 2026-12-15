"use server";

import { register } from "@/client/auth";
import { redirect } from "next/navigation";
import { RegisterActionState, registerSchema } from "./schemas";

export async function registerActionWithState(
  prevState: RegisterActionState,
  formData: FormData,
): Promise<RegisterActionState> {
  const parsed = registerSchema.safeParse({
    email: formData.get("email"),
    password: formData.get("password"),
    confirm_password: formData.get("confirm_password"),
  });

  // handle validation error
  if (!parsed.success) {
    return {
      success: false,
      fieldErrors: parsed.error.flatten().fieldErrors,
    };
  }

  const { error } = await register({
    body: {
      email: parsed.data.email,
      password: parsed.data.password,
      confirm_password: parsed.data.confirm_password,
    },
  });

  // check error
  if (error?.status || 500 >= 400) {
    return {
      success: false,
      message: error?.title,
    };
  }

  redirect("/login");
  return {
    success: true,
    message: "Registrasi berhasil!",
  };
}
