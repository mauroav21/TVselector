"use client";

import { forwardRef, useId, type InputHTMLAttributes } from "react";

interface TextFieldProps extends InputHTMLAttributes<HTMLInputElement> {
  label: string;
}

/** Material-style filled text field with a floating label (pure CSS, via the `peer`/`:placeholder-shown` trick). */
export const TextField = forwardRef<HTMLInputElement, TextFieldProps>(function TextField(
  { label, id, className, ...props },
  ref,
) {
  const generatedId = useId();
  const inputId = id ?? generatedId;

  return (
    <div className="relative">
      <input
        ref={ref}
        id={inputId}
        placeholder=" "
        className={`peer w-full rounded-xl border border-black/10 bg-black/[0.03] px-4 pt-5 pb-2 text-sm text-zinc-900 outline-none transition-all duration-200 focus:border-accent focus:bg-white focus:ring-4 focus:ring-accent/15 dark:border-white/10 dark:bg-white/5 dark:text-zinc-100 dark:focus:border-accent-hover dark:focus:bg-surface-900 dark:focus:ring-accent-hover/15 ${className ?? ""}`}
        {...props}
      />
      <label
        htmlFor={inputId}
        className="pointer-events-none absolute left-4 top-2 text-xs text-zinc-500 transition-all duration-200 peer-placeholder-shown:top-4 peer-placeholder-shown:text-sm peer-focus:top-2 peer-focus:text-xs peer-focus:text-accent dark:text-zinc-400 dark:peer-focus:text-accent-hover"
      >
        {label}
      </label>
    </div>
  );
});
