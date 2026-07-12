import Link from "next/link";

export default function NotFound() {
  return (
    <main className="flex min-h-screen flex-col items-center justify-center gap-4 px-4 text-center">
      <h1 className="text-4xl font-semibold text-zinc-900 dark:text-zinc-100">404</h1>
      <p className="text-zinc-500 dark:text-zinc-400">Esta página no existe.</p>
      <Link href="/" className="text-accent hover:underline">
        Volver al inicio
      </Link>
    </main>
  );
}
