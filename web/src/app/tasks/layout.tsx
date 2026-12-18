import Link from "next/link";
import { LogoutButton } from "@/features/shared/components/logout-button";

export default function ProtectedLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <div className="min-h-screen flex flex-col bg-background">
      {/* Top Navbar */}
      <header className="sticky top-0 z-10 border-b bg-background/95 backdrop-blur">
        <div className="container mx-auto flex h-14 max-w-2xl items-center justify-between px-4">
          <Link href="/tasks" className="font-semibold tracking-tight">
            Hayugawe
          </Link>

          <LogoutButton />
        </div>
      </header>

      {/* Konten Halaman */}
      <main className="container mx-auto max-w-2xl flex-1 px-4 py-8">
        {children}
      </main>
    </div>
  );
}
