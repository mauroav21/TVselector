"use client";

import { useEffect, type ReactNode } from "react";
import { useRouter } from "next/navigation";
import { useAuth } from "@/lib/hooks/useAuth";

/**
 * Client-side route guard — the static-export equivalent of auth.guard.ts.
 * There is no server/edge middleware in a static export, so this renders a
 * blank/loading shell until the client has checked localStorage, then either
 * renders children or redirects to /login/. The protected page never has any
 * server-rendered data to leak; all data comes from client-side API calls
 * that would 401 without a valid token anyway.
 */
export function AuthGuard({ children }: { children: ReactNode }) {
  const { isAuthenticated, ready } = useAuth();
  const router = useRouter();

  useEffect(() => {
    if (ready && !isAuthenticated) {
      router.replace("/login/");
    }
  }, [ready, isAuthenticated, router]);

  if (!ready || !isAuthenticated) {
    return (
      <div className="flex min-h-screen items-center justify-center bg-white dark:bg-surface-950">
        <div className="h-8 w-8 animate-spin rounded-full border-2 border-accent border-t-transparent" />
      </div>
    );
  }

  return <>{children}</>;
}
