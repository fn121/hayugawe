"use server";

import { register } from "@/client/auth";
import { redirect } from "next/navigation";

export async function registerAction(formData: FormData) {
  const rawData = Object.fromEntries(formData.entries());
  const email = String(rawData.email ?? "");
  const password = String(rawData.password ?? "");
  const confirm_password = String(rawData.confirm_password ?? "");

  const { error } = await register({
    body: {
      email,
      password,
      confirm_password,
    },
  });
  if (!error) {
    redirect("/login");
  }
}
