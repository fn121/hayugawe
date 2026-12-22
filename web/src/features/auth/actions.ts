"use server";

import { login, register } from "@/client/auth"; // Sesuaikan path client @hey-api/sdk kamu
import {
  LoginActionState,
  loginSchema,
  RegisterActionState,
  registerSchema,
} from "./schemas";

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

export async function loginActionWithState(
  prevState: LoginActionState,
  formData: FormData,
): Promise<LoginActionState> {
  // 1. Ambil data dari FormData
  const rawData = {
    email: formData.get("email"),
    password: formData.get("password"),
  };

  // 2. Validasi menggunakan Zod
  const validated = loginSchema.safeParse(rawData);

  if (!validated.success) {
    return {
      success: false,
      message: "Please check the errors below.",
      fieldErrors: validated.error.flatten().fieldErrors,
    };
  }

  // 3. Panggil API Backend (menggunakan client yang digenerate)
  try {
    const { error, data } = await login({
      body: {
        email: validated.data.email,
        password: validated.data.password,
      },
    });

    // Tangani error dari response API backend
    if (error) {
      console.error({ error });
      return {
        success: false,
        message: (error as { message?: string }).message || "Failed to login.",
      };
    }

    // 4. Berhasil
    // set token to cookie
    await saveAccessToken(data.access_token);
  } catch (error) {
    console.error({ error });
    // Tangani network error / server down
    return {
      success: false,
      message: "Network error. Please try again later.",
    };
  }

  revalidatePath("/tasks");
  redirect("/tasks");
}

import { cookies } from "next/headers";
import { refresh, revalidatePath } from "next/cache";
import { redirect } from "next/navigation";
import { appConfig } from "@/config/config";

async function saveAccessToken(token: string) {
  const cookieStore = await cookies();
  cookieStore.set(appConfig.auth.accessTokenKey, token, {
    httpOnly: true,
    sameSite: "lax",
    secure: process.env.NODE_ENV === "production",
    path: "/",
  });
}

export async function logoutAction() {
  const cookieStore = await cookies();
  cookieStore.delete(appConfig.auth.accessTokenKey);
  refresh();
}
