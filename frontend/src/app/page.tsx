import { Suspense } from "react";

import { AuthActions } from "@/components/auth/AuthActions";

export default function Home() {
  return (
    <main className="grid min-h-dvh place-items-center px-5 py-10">
      <section aria-labelledby="auth-title" className="w-full max-w-sm rounded-2xl border border-edge bg-surface p-7 sm:p-9">
        <h1 id="auth-title" className="mb-4 text-5xl font-semibold tracking-[-0.04em]">Silabus</h1>
        <Suspense fallback={<p role="status" className="min-h-44 text-muted">Проверяем сессию…</p>}>
          <AuthActions />
        </Suspense>
      </section>
    </main>
  );
}
