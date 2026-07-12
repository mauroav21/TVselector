import { RegisterForm } from "@/components/auth/RegisterForm";

export default function RegisterPage() {
  return (
    <main className="flex min-h-screen flex-col items-center justify-center gap-10 px-4 py-16">
      <div className="animate-fade-up flex flex-col items-center gap-3 text-center">
        <h1 className="text-4xl font-semibold tracking-tight text-zinc-900 sm:text-5xl dark:text-zinc-100">
          <span className="text-accent">TV</span>Selector
        </h1>
        <p className="max-w-xs text-balance text-zinc-500 dark:text-zinc-400">
          Crea una cuenta para empezar a armar su lista.
        </p>
      </div>
      <RegisterForm />
    </main>
  );
}
