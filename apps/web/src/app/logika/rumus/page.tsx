"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect } from "react";
import { useAuthStore } from "@/store/auth-store";
import { useRequireNickname } from "@/hooks/use-profile";
import { BackButton } from "@/components/back-button";
import { clearPostLoginPath, rememberPostLoginPath } from "@/lib/post-login";
import { MODE_INFO, useRumusModesQuery, type RumusMode } from "@/hooks/use-rumus";

// Hub game Logika "Rumus": pilih mode (tebak operasi / tebak angka).
export default function RumusHubPage() {
  const router = useRouter();
  const session = useAuthStore((s) => s.session);
  const hasHydrated = useAuthStore((s) => s.hasHydrated);
  useRequireNickname();
  const modesQuery = useRumusModesQuery();

  useEffect(() => {
    if (!hasHydrated) return;
    if (session === null) {
      rememberPostLoginPath("/logika/rumus");
      router.replace("/login");
    }
  }, [hasHydrated, session, router]);

  useEffect(() => clearPostLoginPath(), []);

  if (!hasHydrated || !session) {
    return (
      <div className="flex min-h-screen items-center justify-center bg-zinc-50 dark:bg-black">
        <p className="text-zinc-500 dark:text-zinc-500">Memuat…</p>
      </div>
    );
  }

  return (
    <div className="flex min-h-screen flex-col bg-zinc-50 font-sans dark:bg-black">
      <header className="flex items-center justify-between px-6 py-5 sm:px-10">
        <Link href="/belajar/logika" className="text-lg font-semibold tracking-tight text-black dark:text-zinc-50">
          MathQuest
        </Link>
      </header>

      <main className="mx-auto flex w-full max-w-2xl flex-1 flex-col gap-6 px-6 py-8">
        <div className="-ml-2 flex items-center gap-1">
          <BackButton href="/belajar/logika" label="Kembali ke Logika" />
          <div className="flex flex-col gap-1">
            <h1 className="text-2xl font-semibold tracking-tight text-black dark:text-zinc-50">🧩 Game Rumus</h1>
            <p className="text-sm text-zinc-500 dark:text-zinc-500">
              Susun rumus biar hasilnya pas target. × dan ÷ dihitung duluan!
            </p>
          </div>
        </div>

        {(["operasi", "angka"] as RumusMode[]).map((mode) => {
          const info = MODE_INFO[mode];
          const levels = modesQuery.data?.find((m) => m.mode === mode)?.levels ?? [];
          const stars = levels.reduce((a, l) => a + l.bestStars, 0);
          const max = levels.reduce((a, l) => a + l.maxStars, 0);
          return (
            <Link
              key={mode}
              href={`/logika/rumus/${mode}`}
              className="flex items-center gap-4 rounded-2xl border-2 border-violet-500 bg-white px-5 py-5 transition-colors hover:bg-violet-50 dark:border-violet-400 dark:bg-zinc-900 dark:hover:bg-violet-500/10"
            >
              <span className="text-3xl">{info.icon}</span>
              <span className="flex flex-1 flex-col gap-0.5">
                <span className="font-semibold text-black dark:text-zinc-50">{info.title}</span>
                <span className="text-sm text-zinc-500 dark:text-zinc-400">{info.desc}</span>
                <span className="font-mono text-xs text-zinc-400 dark:text-zinc-500">{info.example}</span>
              </span>
              <span className="flex shrink-0 flex-col items-end gap-0.5">
                {max > 0 && (
                  <span className="text-xs font-medium text-amber-600 dark:text-amber-400">
                    ⭐ {stars}/{max}
                  </span>
                )}
                <span className="text-sm font-medium text-violet-600 dark:text-violet-400">Main →</span>
              </span>
            </Link>
          );
        })}
      </main>
    </div>
  );
}
