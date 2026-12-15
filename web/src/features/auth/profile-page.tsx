import { getProfile } from "@/client/auth";
import Link from "next/link";
import { Suspense } from "react";

export function ProfilePage() {
  return (
    <div className="flex min-h-svh w-full items-center justify-center p-6 md:p-10">
      <div className="w-full max-w-sm">
        <Suspense fallback={<p>loading...</p>}>
          <Profile />
        </Suspense>
      </div>
    </div>
  );
}

async function Profile() {
  const { response } = await getProfile();

  if (response?.status === 401) {
    return <Unauthorized />;
  }

  return <h1>Profile Page</h1>;
}

function Unauthorized() {
  return (
    <h1>
      Unauthorized. you need to login to access this page{" "}
      <span>
        <Link href={"/auth/login"} className="text-blue-800">
          login
        </Link>
      </span>
    </h1>
  );
}
