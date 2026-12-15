"use server";

import { register } from "@/client/auth"; // Sesuaikan path client @hey-api/sdk kamu
import { RegisterActionState, registerSchema } from "./schemas";

export async function registerActionWithState(
  prevState: RegisterActionState,
  formData: FormData,
): Promise<RegisterActionState> {
  // 1. Ambil data dari FormData
  const rawData = {
    email: formData.get("email"),
    password: formData.get("password"),
    confirm_password: formData.get("confirm_password"),
  };

  // 2. Validasi menggunakan Zod
  const validated = registerSchema.safeParse(rawData);

  if (!validated.success) {
    return {
      success: false,
      message: "Please check the errors below.",
      fieldErrors: validated.error.flatten().fieldErrors,
    };
  }

  // 3. Panggil API Backend (menggunakan client yang digenerate)
  try {
    const { error } = await register({
      body: {
        email: validated.data.email,
        password: validated.data.password,
        confirm_password: validated.data.confirm_password,
      },
    });

    // Tangani error dari response API backend
    if (error) {
      console.error(error);
      return {
        success: false,
        message:
          (error as { message?: string }).message ||
          "Failed to create account. Email might already be registered.",
      };
    }

    // 4. Berhasil
    return {
      success: true,
      message: "Account created successfully! You can now sign in.",
    };
  } catch (error) {
    console.error(error);
    // Tangani network error / server down
    return {
      success: false,
      message: "Network error. Please try again later.",
    };
  }
}
