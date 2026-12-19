import { test, expect } from "@playwright/test";

test.describe("Alur Autentikasi & Proteksi Rute", () => {
  test("mengarahkan pengguna ke halaman login jika belum terautentikasi", async ({
    page,
  }) => {
    // Coba akses halaman yang butuh login (sesuaikan path-nya, misal /tasks atau /dashboard)
    await page.goto("/tasks");

    // Pastikan otomatis ter-redirect ke halaman login
    await expect(page).toHaveURL(/\/auth\/login/);
  });

  test("berhasil login dan menyimpan cookie token", async ({
    page,
    context,
  }) => {
    await page.goto("/auth/login");

    // pastikan masuk login form
    expect(page.getByTestId("login-form")).toBeVisible();

    // Sesuaikan label/placeholder dengan form login kamu
    await page.getByLabel(/email/i).fill("asdf@asdf.asdf");
    await page.getByLabel(/password/i).fill("asdf@asdf.asdf");
    await page.getByRole("button", { name: /login|masuk/i }).click();

    // Pastikan pindah ke halaman utama setelah login
    await expect(page).toHaveURL("/tasks");

    // pastikan tidak ada login form, lalu pastikan masuk ke page task
    await expect(page.getByTestId("login-form")).toBeHidden();

    // pastikan tidak ada login form, lalu pastikan masuk ke page task
    await expect(page.getByTestId("add-task-form")).toBeVisible();

    // Verifikasi cookie autentikasi benar-benar tersimpan di browser
    const cookies = await context.cookies();
    const authCookie = cookies.find((c) => c.name === "access_token");
    expect(authCookie).toBeDefined();
  });
});
