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

test.describe("Alur Manajemen Task", () => {
  test.beforeEach(async ({ page }) => {
    await page.goto("/auth/login");
    await page.getByLabel(/email/i).fill("asdf@asdf.asdf");
    await page.getByLabel(/password/i).fill("asdf@asdf.asdf");
    await page.getByRole("button", { name: /login|masuk/i }).click();
    await expect(page).toHaveURL("/tasks");
  });

  test("berhasil menambah lalu menghapus task", async ({ page }) => {
    const taskTitle = `Task E2E ${Date.now()}`;

    // 1. Tambah task baru lewat form
    const addForm = page.getByTestId("add-task-form");
    await addForm.getByRole("textbox").fill(taskTitle);
    await addForm.getByRole("button").click();

    // 2. Pastikan task muncul di daftar
    const taskItem = page.locator("li", { hasText: taskTitle });
    await expect(taskItem).toBeVisible();

    // 3. Klik tombol hapus pada item task tersebut
    await taskItem.getByRole("button", { name: /hapus tugas/i }).click();

    // 4. Pastikan task hilang dari daftar
    await expect(taskItem).toBeHidden();
  });
});
