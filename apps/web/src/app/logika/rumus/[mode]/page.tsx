"use client";

import Link from "next/link";
import { useParams, useRouter } from "next/navigation";
import { useCallback, useEffect, useState } from "react";
import { isAxiosError } from "axios";
import { useAuthStore } from "@/store/auth-store";
import { useRequireNickname } from "@/hooks/use-profile";
import { BackButton } from "@/components/back-button";
import { clearPostLoginPath, rememberPostLoginPath } from "@/lib/post-login";
import {
  MODE_INFO,
  OP_LABEL,
  useCheckRumusMutation,
  useRumusModesQuery,
  useStartRumusMutation,
  type RumusCheck,
  type RumusLevel,
  type RumusMode,
  type RumusOp,
  type RumusStart,
} from "@/hooks/use-rumus";

// Game Logika "Rumus" per mode. Slot nyimpen indeks: mode operasi -> indeks
// di level.ops, mode angka -> indeks kartu di puzzle.pool (kartu yang udah
// kepake gak bisa dipilih lagi). Tiap "Cek" dikirim ke server, server yang
// ngitung bintang & nyimpen sesi.

type Play = {
  start: RumusStart;
  round: number;
  slots: (number | null)[];
  active: number;
  check: RumusCheck | null; // hasil cek terakhir di soal ini
  stars: number[]; // bintang soal yang udah selesai
  finished: RumusCheck | null; // hasil cek terakhir pas sesi selesai
};

function slotCount(start: RumusStart, round: number) {
  const p = start.puzzles[round];
  return start.mode === "operasi" ? (p.nums?.length ?? 1) - 1 : (p.ops?.length ?? 0) + 1;
}

function freshRound(start: RumusStart, round: number, stars: number[]): Play {
  return {
    start,
    round,
    slots: Array(slotCount(start, round)).fill(null),
    active: 0,
    check: null,
    stars,
    finished: null,
  };
}

export default function RumusGamePage() {
  const router = useRouter();
  const params = useParams<{ mode: string }>();
  const mode = (params.mode === "angka" ? "angka" : "operasi") as RumusMode;
  const info = MODE_INFO[mode];
  const session = useAuthStore((s) => s.session);
  const hasHydrated = useAuthStore((s) => s.hasHydrated);
  useRequireNickname();

  const modesQuery = useRumusModesQuery();
  const startMutation = useStartRumusMutation();
  const checkMutation = useCheckRumusMutation();
  const [play, setPlay] = useState<Play | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!hasHydrated) return;
    if (session === null) {
      rememberPostLoginPath(`/logika/rumus/${mode}`);
      router.replace("/login");
    }
  }, [hasHydrated, session, router, mode]);

  useEffect(() => clearPostLoginPath(), []);

  const levels = modesQuery.data?.find((m) => m.mode === mode)?.levels ?? [];
  const roundOver = play?.check?.roundDone ?? false;
  const busy = checkMutation.isPending;

  const begin = (level: string) => {
    setError(null);
    startMutation.mutate(
      { mode, level },
      {
        onSuccess: (start) => setPlay(freshRound(start, 0, [])),
        onError: () => setError("Gagal mulai. Coba lagi ya."),
      },
    );
  };

  const pick = useCallback((value: number) => {
    setPlay((p) => {
      if (!p || p.check?.roundDone) return p;
      if (p.start.mode === "angka" && p.slots.includes(value)) return p; // kartu udah kepake
      const slots = [...p.slots];
      slots[p.active] = value;
      const nextEmpty = slots.findIndex((s, i) => s === null && i > p.active);
      const anyEmpty = slots.indexOf(null);
      const active = nextEmpty >= 0 ? nextEmpty : anyEmpty >= 0 ? anyEmpty : p.active;
      return { ...p, slots, active, check: null };
    });
  }, []);

  const clear = useCallback(() => {
    setPlay((p) => {
      if (!p || p.check?.roundDone) return p;
      const slots = [...p.slots];
      let i = p.active;
      if (slots[i] === null && i > 0) i -= 1;
      slots[i] = null;
      return { ...p, slots, active: i, check: null };
    });
  }, []);

  const submit = useCallback(() => {
    if (!play || play.check?.roundDone || play.slots.includes(null) || busy) return;
    const puzzle = play.start.puzzles[play.round];
    const filled = play.slots as number[];
    const answer =
      play.start.mode === "operasi"
        ? { ops: filled.map((i) => play.start.level.ops[i]) }
        : { nums: filled.map((i) => puzzle.pool![i]) };
    setError(null);
    checkMutation.mutate(
      { sessionId: play.start.sessionId, round: play.round, ...answer },
      {
        onSuccess: (check) =>
          setPlay((p) => {
            if (!p) return p;
            const stars = check.roundDone ? [...p.stars, check.stars] : p.stars;
            return { ...p, check, stars };
          }),
        onError: (err) => {
          const code = isAxiosError(err) ? (err.response?.data as { error?: string })?.error : undefined;
          setError(
            code === "session_finished" || code === "wrong_round"
              ? "Sesi ini udah gak bisa dilanjut. Mulai ulang ya."
              : "Gagal ngecek jawaban. Coba lagi.",
          );
        },
      },
    );
  }, [play, busy, checkMutation]);

  const next = useCallback(() => {
    setPlay((p) => {
      if (!p?.check?.roundDone) return p;
      if (p.check.finished) return { ...p, finished: p.check };
      return freshRound(p.start, p.round + 1, p.stars);
    });
  }, []);

  // Keyboard: + - * x / buat operasi (mode operasi), Backspace hapus,
  // Enter cek/lanjut, panah pindah slot.
  useEffect(() => {
    if (!play || play.finished) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.metaKey || e.ctrlKey || e.altKey) return;
      const opKey: Record<string, string> = { "+": "+", "-": "-", "*": "×", x: "×", X: "×", "/": "÷", ":": "÷" };
      const opIndex = play.start.mode === "operasi" && opKey[e.key] ? play.start.level.ops.indexOf(opKey[e.key] as RumusOp) : -1;
      if (opIndex >= 0) {
        e.preventDefault();
        pick(opIndex);
      } else if (e.key === "Backspace") {
        e.preventDefault();
        clear();
      } else if (e.key === "Enter") {
        e.preventDefault();
        if (roundOver) next();
        else submit();
      } else if (e.key === "ArrowLeft" || e.key === "ArrowRight") {
        const d = e.key === "ArrowLeft" ? -1 : 1;
        setPlay((p) => (p ? { ...p, active: Math.min(p.slots.length - 1, Math.max(0, p.active + d)) } : p));
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [play, roundOver, pick, clear, submit, next]);

  if (!hasHydrated || !session) {
    return (
      <div className="flex min-h-screen items-center justify-center bg-zinc-50 dark:bg-black">
        <p className="text-zinc-500 dark:text-zinc-500">Memuat…</p>
      </div>
    );
  }

  const totalStars = play?.stars.reduce((a, b) => a + b, 0) ?? 0;

  return (
    <div className="flex min-h-screen flex-col bg-zinc-50 font-sans dark:bg-black">
      <header className="flex items-center justify-between px-6 py-5 sm:px-10">
        <Link href="/logika/rumus" className="text-lg font-semibold tracking-tight text-black dark:text-zinc-50">
          MathQuest
        </Link>
        {play && !play.finished && <span className="text-sm font-medium text-amber-500">⭐ {totalStars}</span>}
      </header>

      <main className="mx-auto flex w-full max-w-2xl flex-1 flex-col gap-6 px-6 py-8">
        <div className="-ml-2 flex items-center gap-1">
          {play ? (
            <button
              type="button"
              onClick={() => setPlay(null)}
              aria-label="Pilih level"
              title="Pilih level"
              className="flex h-9 w-9 shrink-0 items-center justify-center rounded-full text-xl text-zinc-600 transition-colors hover:bg-black/[.06] dark:text-zinc-400 dark:hover:bg-white/[.08]"
            >
              ←
            </button>
          ) : (
            <BackButton href="/logika/rumus" label="Ganti mode" />
          )}
          <div className="flex flex-col gap-0.5">
            <h1 className="text-2xl font-semibold tracking-tight text-black dark:text-zinc-50">
              {info.icon} {info.title}
            </h1>
            <p className="text-sm text-zinc-500 dark:text-zinc-500">
              {play ? `${play.start.level.name} · ${play.start.level.desc}` : info.desc}
            </p>
          </div>
        </div>

        {error && (
          <p className="rounded-2xl border border-red-200 bg-red-50 px-5 py-3 text-sm text-red-800 dark:border-red-500/30 dark:bg-red-500/10 dark:text-red-200">
            {error}
          </p>
        )}

        {!play && (
          <LevelPicker
            mode={mode}
            levels={levels}
            loading={modesQuery.isLoading}
            starting={startMutation.isPending ? (startMutation.variables?.level ?? null) : null}
            onPick={begin}
          />
        )}

        {play?.finished && (
          <Summary
            play={play}
            result={play.finished}
            onRetry={() => begin(play.start.level.code)}
            onMenu={() => setPlay(null)}
          />
        )}

        {play && !play.finished && (
          <Round
            play={play}
            busy={busy}
            onSelectSlot={(i) => setPlay((p) => (p ? { ...p, active: i } : p))}
            onPick={pick}
            onClear={clear}
            onCheck={submit}
            onNext={next}
          />
        )}
      </main>
    </div>
  );
}

function LevelPicker({
  mode,
  levels,
  loading,
  starting,
  onPick,
}: {
  mode: RumusMode;
  levels: RumusLevel[];
  loading: boolean;
  starting: string | null;
  onPick: (code: string) => void;
}) {
  return (
    <div className="flex flex-col gap-4">
      <div className="rounded-2xl border border-violet-200 bg-violet-50 px-5 py-4 text-sm text-violet-900 dark:border-violet-500/30 dark:bg-violet-500/10 dark:text-violet-200">
        <p className="font-semibold">Cara main</p>
        <p className="mt-1">
          Contoh: <span className="font-mono">{MODE_INFO[mode].example}</span>. Ingat, <b>× dan ÷ dihitung duluan</b>, baru
          + dan − dari kiri.
          {mode === "angka" && " Tiap kartu cuma bisa dipakai sekali, dan ada kartu pengecoh."} Tiap soal ada 3
          kesempatan: benar di percobaan pertama dapet ⭐⭐⭐.
        </p>
      </div>
      {loading && <p className="text-sm text-zinc-500">Memuat level…</p>}
      {levels.map((level, i) => (
        <button
          key={level.code}
          type="button"
          disabled={starting !== null}
          onClick={() => onPick(level.code)}
          className="flex items-center gap-4 rounded-2xl border border-black/[.08] bg-white px-5 py-4 text-left transition-colors hover:border-violet-400 disabled:opacity-60 dark:border-white/[.145] dark:bg-zinc-900"
        >
          <span className="flex h-9 w-9 shrink-0 items-center justify-center rounded-full bg-violet-600 text-sm font-semibold text-white dark:bg-violet-500">
            {i + 1}
          </span>
          <span className="flex flex-1 flex-col">
            <span className="font-semibold text-black dark:text-zinc-50">{level.name}</span>
            <span className="text-xs text-zinc-500">
              {level.desc} · {level.rounds} soal
            </span>
          </span>
          {level.played > 0 && (
            <span className="shrink-0 text-xs font-medium text-amber-600 dark:text-amber-400">
              ⭐ {level.bestStars}/{level.maxStars}
            </span>
          )}
          <span className="shrink-0 text-sm font-medium text-violet-600 dark:text-violet-400">
            {starting === level.code ? "Memuat…" : "Main →"}
          </span>
        </button>
      ))}
    </div>
  );
}

function Round({
  play,
  busy,
  onSelectSlot,
  onPick,
  onClear,
  onCheck,
  onNext,
}: {
  play: Play;
  busy: boolean;
  onSelectSlot: (i: number) => void;
  onPick: (value: number) => void;
  onClear: () => void;
  onCheck: () => void;
  onNext: () => void;
}) {
  const { start, round, slots, active, check } = play;
  const puzzle = start.puzzles[round];
  const isOperasi = start.mode === "operasi";
  const roundOver = check?.roundDone ?? false;
  const triesLeft = check ? check.triesLeft : start.maxTries;
  const reveal = check?.answer;

  // Isi yang ditampilin di slot: pas kesempatan habis, tampilin kunci jawaban.
  const slotText = (i: number): string => {
    if (reveal) return isOperasi ? OP_LABEL[reveal.ops[i]] : String(reveal.nums[i]);
    const v = slots[i];
    if (v === null) return "?";
    return isOperasi ? OP_LABEL[start.level.ops[v]] : String(puzzle.pool![v]);
  };

  const slotClass = (i: number, wide: boolean) =>
    `flex items-center justify-center border-2 font-mono font-bold transition-colors ${
      wide
        ? "h-12 min-w-12 rounded-xl px-2 text-xl sm:h-14 sm:min-w-14 sm:text-2xl"
        : "h-10 w-10 rounded-full text-xl sm:h-12 sm:w-12"
    } ${
      reveal
        ? "border-amber-400 text-amber-600 dark:text-amber-400"
        : check?.correct
          ? "border-green-500 text-green-600 dark:text-green-400"
          : i === active
            ? "border-violet-500 bg-violet-50 text-violet-700 dark:bg-violet-500/10 dark:text-violet-300"
            : "border-dashed border-zinc-300 text-zinc-700 dark:border-zinc-600 dark:text-zinc-300"
    }`;

  const fixedNum = "flex h-12 min-w-12 items-center justify-center rounded-xl bg-zinc-100 px-2 font-mono text-xl font-semibold text-black sm:h-14 sm:min-w-14 sm:text-2xl dark:bg-zinc-800 dark:text-zinc-50";
  const fixedOp = "flex h-10 w-8 items-center justify-center font-mono text-2xl font-bold text-zinc-500 sm:h-12";

  const numberCount = isOperasi ? puzzle.nums!.length : puzzle.ops!.length + 1;

  return (
    <div className="flex flex-col gap-6">
      <div className="flex items-center justify-between text-xs text-zinc-500">
        <span>
          Soal {round + 1}/{start.level.rounds}
        </span>
        <span>
          Kesempatan{" "}
          {Array.from({ length: start.maxTries }).map((_, i) => (
            <span key={i} className={i < triesLeft ? "text-violet-500" : "text-zinc-300 dark:text-zinc-700"}>
              ●
            </span>
          ))}
        </span>
      </div>

      <div className="flex flex-col items-center gap-6 rounded-3xl border border-black/[.08] bg-white px-4 py-8 dark:border-white/[.145] dark:bg-zinc-900">
        <div className="flex flex-col items-center">
          <span className="text-xs font-semibold tracking-wide text-zinc-500 uppercase">Target</span>
          <span className="text-5xl font-bold tracking-tight text-violet-600 dark:text-violet-400">{puzzle.target}</span>
        </div>

        <div className="flex flex-wrap items-center justify-center gap-1.5 sm:gap-2">
          {Array.from({ length: numberCount }).map((_, i) => (
            <div key={i} className="flex items-center gap-1.5 sm:gap-2">
              {isOperasi ? (
                <span className={fixedNum}>{puzzle.nums![i]}</span>
              ) : (
                <button
                  type="button"
                  onClick={() => onSelectSlot(i)}
                  disabled={roundOver}
                  aria-label={`Angka ke-${i + 1}`}
                  className={slotClass(i, true)}
                >
                  {slotText(i)}
                </button>
              )}
              {i < numberCount - 1 &&
                (isOperasi ? (
                  <button
                    type="button"
                    onClick={() => onSelectSlot(i)}
                    disabled={roundOver}
                    aria-label={`Operasi ke-${i + 1}`}
                    className={slotClass(i, false)}
                  >
                    {slotText(i)}
                  </button>
                ) : (
                  <span className={fixedOp}>{OP_LABEL[puzzle.ops![i]]}</span>
                ))}
            </div>
          ))}
        </div>

        {!roundOver && (
          <div className="flex flex-wrap justify-center gap-2">
            {isOperasi
              ? start.level.ops.map((op, i) => (
                  <button
                    key={op}
                    type="button"
                    onClick={() => onPick(i)}
                    className="flex h-14 w-14 items-center justify-center rounded-2xl bg-violet-600 font-mono text-2xl font-bold text-white transition-colors hover:bg-violet-700 dark:bg-violet-500 dark:hover:bg-violet-400"
                  >
                    {OP_LABEL[op]}
                  </button>
                ))
              : puzzle.pool!.map((n, i) => {
                  const used = slots.includes(i);
                  return (
                    <button
                      key={i}
                      type="button"
                      onClick={() => onPick(i)}
                      disabled={used}
                      className="flex h-14 min-w-14 items-center justify-center rounded-2xl bg-violet-600 px-2 font-mono text-2xl font-bold text-white transition-colors hover:bg-violet-700 disabled:bg-zinc-200 disabled:text-zinc-400 dark:bg-violet-500 dark:hover:bg-violet-400 dark:disabled:bg-zinc-800 dark:disabled:text-zinc-600"
                    >
                      {n}
                    </button>
                  );
                })}
            <button
              type="button"
              onClick={onClear}
              aria-label="Hapus"
              className="flex h-14 w-14 items-center justify-center rounded-2xl border border-black/[.08] text-xl text-zinc-600 transition-colors hover:bg-black/[.04] dark:border-white/[.145] dark:text-zinc-400 dark:hover:bg-white/[.06]"
            >
              ⌫
            </button>
          </div>
        )}
      </div>

      {check && <FeedbackBox check={check} target={puzzle.target} maxTries={start.maxTries} />}

      {roundOver ? (
        <button
          type="button"
          onClick={onNext}
          className="rounded-full bg-foreground px-6 py-3 text-sm font-medium text-background transition-colors hover:bg-[#383838] dark:hover:bg-[#ccc]"
        >
          {check?.finished ? "Lihat hasil" : "Lanjut →"}
        </button>
      ) : (
        <button
          type="button"
          onClick={onCheck}
          disabled={slots.includes(null) || busy}
          className="rounded-full bg-foreground px-6 py-3 text-sm font-medium text-background transition-colors hover:bg-[#383838] disabled:cursor-not-allowed disabled:opacity-40 dark:hover:bg-[#ccc]"
        >
          {busy ? "Ngecek…" : "Cek"}
        </button>
      )}
    </div>
  );
}

function Steps({ steps }: { steps: string[] }) {
  return (
    <ol className="mt-2 flex flex-col gap-0.5 font-mono text-sm">
      {steps.map((s, i) => (
        <li key={i}>
          {i === 0 ? "" : "= "}
          {s}
        </li>
      ))}
    </ol>
  );
}

function FeedbackBox({ check, target, maxTries }: { check: RumusCheck; target: number; maxTries: number }) {
  if (check.correct) {
    return (
      <div className="rounded-2xl border border-green-200 bg-green-50 px-5 py-4 text-green-900 dark:border-green-500/30 dark:bg-green-500/10 dark:text-green-200">
        <p className="font-semibold">
          Pas! {"⭐".repeat(check.stars)}
          <span className="opacity-30">{"⭐".repeat(maxTries - check.stars)}</span>
        </p>
        <Steps steps={check.steps} />
      </div>
    );
  }
  const yours =
    check.value === null ? "Ada pembagian dengan 0, gak bisa dihitung." : `Rumusmu hasilnya ${check.value}, belum ${target}.`;
  if (check.answer) {
    return (
      <div className="flex flex-col gap-3">
        <div className="rounded-2xl border border-red-200 bg-red-50 px-5 py-4 text-red-900 dark:border-red-500/30 dark:bg-red-500/10 dark:text-red-200">
          <p className="font-semibold">{yours}</p>
          <Steps steps={check.steps} />
        </div>
        <div className="rounded-2xl border border-amber-200 bg-amber-50 px-5 py-4 text-amber-900 dark:border-amber-500/30 dark:bg-amber-500/10 dark:text-amber-200">
          <p className="font-semibold">Kesempatan habis. Salah satu jawabannya:</p>
          <Steps steps={check.answer.steps} />
        </div>
      </div>
    );
  }
  return (
    <div className="rounded-2xl border border-red-200 bg-red-50 px-5 py-4 text-red-900 dark:border-red-500/30 dark:bg-red-500/10 dark:text-red-200">
      <p className="font-semibold">
        {yours} Sisa {check.triesLeft} kesempatan.
      </p>
      <Steps steps={check.steps} />
    </div>
  );
}

function Summary({
  play,
  result,
  onRetry,
  onMenu,
}: {
  play: Play;
  result: RumusCheck;
  onRetry: () => void;
  onMenu: () => void;
}) {
  const { totalStars, maxStars, bestStars } = result;
  const solved = play.stars.filter((s) => s > 0).length;
  return (
    <div className="flex flex-col items-center gap-6 rounded-3xl border border-black/[.08] bg-white px-6 py-10 text-center dark:border-white/[.145] dark:bg-zinc-900">
      <span className="text-5xl">{totalStars === maxStars ? "🏆" : totalStars >= maxStars / 2 ? "🎉" : "💪"}</span>
      <div className="flex flex-col gap-1">
        <p className="text-3xl font-bold text-black dark:text-zinc-50">
          ⭐ {totalStars}/{maxStars}
        </p>
        <p className="text-sm text-zinc-500">
          {solved}/{play.start.level.rounds} soal kejawab · rekor {bestStars}/{maxStars}
          {totalStars === bestStars && totalStars > 0 ? " (baru!)" : ""}
        </p>
      </div>
      <div className="flex gap-1 text-lg">
        {play.stars.map((s, i) => (
          <span key={i} title={`Soal ${i + 1}: ${s} bintang`}>
            {s === 3 ? "🟣" : s === 2 ? "🔵" : s === 1 ? "🟡" : "⚪"}
          </span>
        ))}
      </div>
      <div className="flex gap-3">
        <button
          type="button"
          onClick={onRetry}
          className="rounded-full bg-foreground px-6 py-3 text-sm font-medium text-background transition-colors hover:bg-[#383838] dark:hover:bg-[#ccc]"
        >
          Main lagi
        </button>
        <button
          type="button"
          onClick={onMenu}
          className="rounded-full border border-black/[.08] px-6 py-3 text-sm font-medium text-zinc-700 transition-colors hover:bg-black/[.04] dark:border-white/[.145] dark:text-zinc-300 dark:hover:bg-white/[.06]"
        >
          Ganti level
        </button>
      </div>
    </div>
  );
}
