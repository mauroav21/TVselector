import { RegisterForm } from "@/components/auth/RegisterForm";

export default function RegisterPage() {
  return (
    <main className="flex min-h-screen flex-col items-center justify-center gap-8 px-4">
      <h1 className="text-2xl font-semibold text-zinc-900 dark:text-zinc-100">
        <span className="text-accent">TV</span>Selector
      </h1>
      <RegisterForm />
    </main>
  );
}
