import { NextRequest, NextResponse } from "next/server";
import { jwtVerify } from "jose";

const AUTH_PAGES = ["/auth/login", "/auth/register"];

async function isValidToken(token: string): Promise<boolean> {
  const jwtSecret = process.env.JWT_SECRET;
  if (!jwtSecret) {
    throw new Error("JWT_SECRET env is missing!");
  }

  try {
    const secret = new TextEncoder().encode(jwtSecret);
    await jwtVerify(token, secret);
    return true;
  } catch (error) {
    // Token invalid, signature salah, atau sudah kedaluwarsa (expired)
    console.error(error);
    return false;
  }
}

export async function proxy(request: NextRequest) {
  const { pathname, search } = request.nextUrl;
  const token = request.cookies.get("access_token")?.value;
  const isAuthPage = AUTH_PAGES.some((page) => pathname.startsWith(page));

  // Verifikasi token hanya jika ada
  const hasValidSession = token ? await isValidToken(token) : false;

  // 1. Sudah login, tapi mencoba buka halaman login / register -> lempar ke home/dashboard
  if (isAuthPage && hasValidSession) {
    return NextResponse.redirect(new URL("/", request.url));
  }

  // 2. Belum login / token expired, dan mengakses halaman terproteksi -> lempar ke login + simpan original path
  if (!isAuthPage && !hasValidSession) {
    const loginUrl = new URL("/auth/login", request.url);
    const originalPath = `${pathname}${search}`;
    loginUrl.searchParams.set("redirect", originalPath);

    const response = NextResponse.redirect(loginUrl);
    // Hapus cookie jika ternyata tokennya expired/rusak agar bersih
    if (token) {
      response.cookies.delete("access_token");
    }
    return response;
  }

  return NextResponse.next();
}

export const config = {
  matcher: [
    // Exclude API routes, static files, image optimizations, dan file gambar/favicon
    "/((?!api|_next/static|_next/image|favicon.ico|.*\\.(?:png|jpg|jpeg|svg|webp)$).*)",
  ],
};
