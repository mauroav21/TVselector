import Link from "next/link";
import { Button } from "@/components/ui/Button";

export default function NotFound() {
  return (
    <main className="animate-fade-up flex min-h-screen flex-col items-center justify-center gap-4 px-4 text-center">
      <h1 className="text-6xl font-semibold tracking-tight text-zinc-900 dark:text-zinc-100">404</h1>
      <p className="text-zinc-500 dark:text-zinc-400">Esta página no existe.</p>
      <Link href="/">
        <Button variant="secondary" className="mt-2">
          Volver al inicio
        </Button>
      </Link>
    </main>
  );
}
