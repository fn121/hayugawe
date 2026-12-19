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

  // test("berhasil login dan menyimpan cookie token", async ({
  //   page,
  //   context,
  // }) => {
  //   await page.goto("/login");

  //   // Sesuaikan label/placeholder dengan form login kamu
  //   await page.getByLabel(/email/i).fill("user@example.com");
  //   await page.getByLabel(/password/i).fill("password123");
  //   await page.getByRole("button", { name: /login|masuk/i }).click();

  //   // Pastikan pindah ke halaman utama setelah login
  //   await expect(page).toHaveURL("/tasks");

  //   // Verifikasi cookie autentikasi benar-benar tersimpan di browser
  //   const cookies = await context.cookies();
  //   const authCookie = cookies.find((c) => c.name === "access_token");
  //   expect(authCookie).toBeDefined();
  // });
});
