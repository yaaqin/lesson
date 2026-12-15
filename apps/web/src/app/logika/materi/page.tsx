"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect } from "react";
import { useAuthStore } from "@/store/auth-store";
import { useRequireNickname } from "@/hooks/use-profile";
import { BackButton } from "@/components/back-button";
import { LogikaTabs } from "@/components/logika-tabs";
import { clearPostLoginPath, rememberPostLoginPath } from "@/lib/post-login";
import { useBatchesQuery, useChallengesForBatchesQuery, useMeQuery } from "@/hooks/use-curriculum";
import { useLogikaMaterialsQuery, type LogikaMaterialItem } from "@/hooks/use-logika-materi";

// Daftar materi Latihan Logika, dikelompokin per batch. Status (selesai /
// kekunci) diambil dari challenge yang dirujuk materinya -- materinya sendiri
// selalu bisa dibaca.
export default function LogikaMateriListPage() {
  const router = useRouter();
  const session = useAuthStore((s) => s.session);
  const hasHydrated = useAuthStore((s) => s.hasHydrated);
  useRequireNickname();

  useEffect(() => {
    if (!hasHydrated) return;
    if (session === null) {
      rememberPostLoginPath("/logika/materi");
      router.replace("/login");
    }
  }, [hasHydrated, session, router]);

  useEffect(() => clearPostLoginPath(), []);

  const meQuery = useMeQuery();
  const materialsQuery = useLogikaMaterialsQuery();
  const batchesQuery = useBatchesQuery("logika");
  const challengesQuery = useChallengesForBatchesQuery(batchesQuery.data);
  const challengeById = new Map(challengesQuery.data.map((c) => [c.id, c]));

  if (!hasHydrated || !session) {
    return (
      <div className="flex min-h-screen items-center justify-center bg-zinc-50 dark:bg-black">
        <p className="text-zinc-500 dark:text-zinc-500">Memuat…</p>
      </div>
    );
  }

  const groups: { batchName: string; items: LogikaMaterialItem[] }[] = [];
  for (const item of materialsQuery.data ?? []) {
    const last = groups[groups.length - 1];
    if (last && last.batchName === item.batchName) last.items.push(item);
    else groups.push({ batchName: item.batchName, items: [item] });
  }

  const lives = meQuery.data?.livesRemaining ?? 0;
  const streak = meQuery.data?.currentStreak ?? 0;

  return (
    <div className="flex min-h-screen flex-col bg-zinc-50 font-sans dark:bg-black">
      <header className="flex items-center justify-between px-6 py-5 sm:px-10">
        <Link href="/belajar/logika" className="text-lg font-semibold tracking-tight text-black dark:text-zinc-50">
          MathQuest
        </Link>
        <div className="flex items-center gap-4 text-sm">
          <span className="flex items-center gap-1">
            {Array.from({ length: 3 }).map((_, i) => (
              <span key={i} className={i < lives ? "text-red-500" : "text-zinc-300 dark:text-zinc-700"}>
                ❤️
              </span>
            ))}
          </span>
          <span className="flex items-center gap-1 font-medium text-orange-500">🔥 {streak}</span>
        </div>
      </header>

      <main className="mx-auto flex w-full max-w-3xl flex-1 flex-col gap-8 px-6 py-8">
        <div className="-ml-2 flex items-center gap-1">
          <BackButton href="/" label="Ganti pelajaran" />
          <h1 className="text-2xl font-semibold tracking-tight text-black dark:text-zinc-50">Latihan Logika</h1>
        </div>

        <LogikaTabs active="belajar" />

        <p className="-mt-4 text-sm text-zinc-500 dark:text-zinc-400">
          Pilih materi yang mau dipelajari. Tiap materi ada penjelasan, contoh soal yang dibahas, dan tombol buat
          langsung ngerjain soalnya.
        </p>

        {materialsQuery.isLoading && <p className="text-sm text-zinc-500">Memuat materi…</p>}
        {materialsQuery.isError && <p className="text-sm text-red-600">Gagal memuat materi. Coba muat ulang.</p>}

        {groups.map((group) => (
          <section key={group.batchName} className="flex flex-col gap-3">
            <h2 className="text-xs font-semibold tracking-wide text-zinc-500 uppercase dark:text-zinc-500">
              {group.batchName}
            </h2>
            {group.items.map((item) => {
              const challenge = challengeById.get(item.challengeId);
              return (
                <Link
                  key={item.code}
                  href={`/logika/materi/${item.code}`}
                  className="flex items-center gap-4 rounded-2xl border border-black/[.08] bg-white px-5 py-4 transition-colors hover:border-violet-400 dark:border-white/[.145] dark:bg-zinc-900"
                >
                  <span className="text-2xl">📖</span>
                  <span className="flex flex-1 flex-col gap-0.5">
                    <span className="font-semibold text-black dark:text-zinc-50">{item.title}</span>
                    <span className="text-sm text-zinc-500 dark:text-zinc-400">{item.summary}</span>
                  </span>
                  {challenge?.completed ? (
                    <span className="shrink-0 rounded-full bg-green-100 px-3 py-1 text-xs font-medium text-green-700 dark:bg-green-500/10 dark:text-green-400">
                      Soal selesai ✓
                    </span>
                  ) : challenge?.locked ? (
                    <span className="shrink-0 text-xs text-zinc-400" title="Soalnya masih kekunci, materinya bisa dibaca">
                      🔒 soal
                    </span>
                  ) : null}
                  <span className="shrink-0 text-sm font-medium text-violet-600 dark:text-violet-400">Baca →</span>
                </Link>
              );
            })}
          </section>
        ))}
      </main>
    </div>
  );
}
