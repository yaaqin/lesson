"use client";

import Link from "next/link";
import { useParams, useRouter } from "next/navigation";
import { useEffect } from "react";
import { useAuthStore } from "@/store/auth-store";
import { useRequireNickname } from "@/hooks/use-profile";
import { BackButton } from "@/components/back-button";
import { CourseMaterial } from "@/components/course-material";
import { clearPostLoginPath, rememberPostLoginPath } from "@/lib/post-login";
import { useBatchesQuery, useChallengesForBatchesQuery, useMeQuery, type ChallengeListItem } from "@/hooks/use-curriculum";
import { useLogikaMaterialQuery } from "@/hooks/use-logika-materi";

// Halaman satu materi Logika. Tombol "Kerjakan soal sekarang" langsung ke
// halaman challenge-nya (/belajar/logika/{id}); nyawa & kunci batch dicek
// server pas challenge dimulai, sama persis kayak masuk dari daftar soal.
export default function LogikaMateriPage() {
  const router = useRouter();
  const params = useParams<{ code: string }>();
  const session = useAuthStore((s) => s.session);
  const hasHydrated = useAuthStore((s) => s.hasHydrated);
  useRequireNickname();

  useEffect(() => {
    if (!hasHydrated) return;
    if (session === null) {
      rememberPostLoginPath(`/logika/materi/${params.code}`);
      router.replace("/login");
    }
  }, [hasHydrated, session, router, params.code]);

  useEffect(() => clearPostLoginPath(), []);

  const meQuery = useMeQuery();
  const materialQuery = useLogikaMaterialQuery(params.code);
  const batchesQuery = useBatchesQuery("logika");
  const challengesQuery = useChallengesForBatchesQuery(batchesQuery.data);
  const material = materialQuery.data;
  const challenge = challengesQuery.data.find((c) => c.id === material?.challengeId);

  // Ganti materi lewat prev/next -> mulai dari atas lagi.
  useEffect(() => {
    window.scrollTo(0, 0);
  }, [params.code]);

  if (!hasHydrated || !session) {
    return (
      <div className="flex min-h-screen items-center justify-center bg-zinc-50 dark:bg-black">
        <p className="text-zinc-500 dark:text-zinc-500">Memuat…</p>
      </div>
    );
  }

  const lives = meQuery.data?.livesRemaining ?? 0;

  return (
    <div className="flex min-h-screen flex-col bg-zinc-50 font-sans dark:bg-black">
      <header className="flex items-center justify-between px-6 py-5 sm:px-10">
        <Link href="/logika/materi" className="text-lg font-semibold tracking-tight text-black dark:text-zinc-50">
          MathQuest
        </Link>
        <span className="flex items-center gap-1 text-sm">
          {Array.from({ length: 3 }).map((_, i) => (
            <span key={i} className={i < lives ? "text-red-500" : "text-zinc-300 dark:text-zinc-700"}>
              ❤️
            </span>
          ))}
        </span>
      </header>

      <main className="mx-auto flex w-full max-w-3xl flex-1 flex-col gap-6 px-6 py-8">
        <div className="-ml-2 flex items-start gap-1">
          <BackButton href="/logika/materi" label="Daftar materi" />
          <div className="flex flex-col gap-1">
            {material && (
              <span className="text-xs font-semibold tracking-wide text-violet-600 uppercase dark:text-violet-400">
                {material.batchName}
              </span>
            )}
            <h1 className="text-2xl font-semibold tracking-tight text-black dark:text-zinc-50">
              {material?.title ?? (materialQuery.isLoading ? "Memuat…" : "Materi")}
            </h1>
            {material && <p className="text-sm text-zinc-500 dark:text-zinc-400">{material.summary}</p>}
          </div>
        </div>

        {materialQuery.isError && (
          <div className="flex flex-col items-start gap-3 rounded-2xl border border-black/[.08] bg-white px-5 py-4 dark:border-white/[.145] dark:bg-zinc-900">
            <p className="text-zinc-600 dark:text-zinc-400">Materi ini gak ketemu.</p>
            <Link href="/logika/materi" className="text-sm font-medium text-violet-600 dark:text-violet-400">
              ← Balik ke daftar materi
            </Link>
          </div>
        )}

        {material && (
          <>
            <article className="rounded-3xl border border-black/[.08] bg-white px-5 py-6 sm:px-8 dark:border-white/[.145] dark:bg-zinc-900">
              <CourseMaterial blocks={material.material} outputLabel="Jawaban" />
            </article>

            <PracticeCard challenge={challenge} challengeName={material.challengeName} lives={lives} />

            <nav className="grid grid-cols-2 gap-3">
              {material.prevCode ? (
                <Link
                  href={`/logika/materi/${material.prevCode}`}
                  replace
                  className="rounded-2xl border border-black/[.08] px-4 py-3 text-sm font-medium text-zinc-600 transition-colors hover:bg-black/[.04] dark:border-white/[.145] dark:text-zinc-400 dark:hover:bg-white/[.06]"
                >
                  ← Materi sebelumnya
                </Link>
              ) : (
                <span />
              )}
              {material.nextCode && (
                <Link
                  href={`/logika/materi/${material.nextCode}`}
                  replace
                  className="rounded-2xl border border-black/[.08] px-4 py-3 text-right text-sm font-medium text-zinc-600 transition-colors hover:bg-black/[.04] dark:border-white/[.145] dark:text-zinc-400 dark:hover:bg-white/[.06]"
                >
                  Materi berikutnya →
                </Link>
              )}
            </nav>
          </>
        )}
      </main>
    </div>
  );
}

function PracticeCard({
  challenge,
  challengeName,
  lives,
}: {
  challenge: ChallengeListItem | undefined;
  challengeName: string;
  lives: number;
}) {
  const locked = challenge?.locked ?? false;
  return (
    <div className="flex flex-col gap-4 rounded-3xl border-2 border-violet-500 bg-white px-5 py-5 dark:border-violet-400 dark:bg-zinc-900">
      <div className="flex flex-col gap-1">
        <span className="font-semibold text-black dark:text-zinc-50">Udah paham? Langsung coba soalnya</span>
        <span className="text-sm text-zinc-500 dark:text-zinc-400">
          {challengeName}
          {challenge &&
            ` · ${challenge.questionCountRequired} soal · lulus minimal ${challenge.passThresholdPercent}% · ${challenge.timeLimitSeconds}s / soal`}
          {challenge?.completed && " · udah pernah lulus ✓"}
        </span>
      </div>

      {locked ? (
        <div className="rounded-2xl bg-zinc-100 px-4 py-3 text-sm text-zinc-600 dark:bg-zinc-800 dark:text-zinc-400">
          🔒 Soal ini masih kekunci.{" "}
          {challenge?.lockReason === "exam"
            ? "Lulus latihan lain di batch ini dulu buat buka ujiannya."
            : "Lulus ujian batch sebelumnya dulu buat buka soal ini. Materinya tetap bisa kamu pelajari."}
        </div>
      ) : (
        <>
          <Link
            href={challenge ? `/belajar/logika/${challenge.id}` : "#"}
            aria-disabled={!challenge}
            className={`rounded-full bg-violet-600 px-6 py-3 text-center text-sm font-semibold text-white transition-colors hover:bg-violet-700 dark:bg-violet-500 dark:hover:bg-violet-400 ${
              challenge ? "" : "pointer-events-none opacity-50"
            }`}
          >
            Kerjakan soal sekarang →
          </Link>
          <p className="text-center text-xs text-zinc-500">
            {lives > 0
              ? `Pakai sistem nyawa kayak biasa: kamu punya ${lives} ❤️ hari ini.`
              : "Nyawamu kelihatan habis. Nyawa diisi ulang tiap hari dan dicek lagi pas soal dimulai."}
          </p>
        </>
      )}
    </div>
  );
}
