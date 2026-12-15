import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { privateApi } from "@/lib/http";

// Game Logika "Rumus" -- kontrak lengkap lihat services/api
// internal/rumussvc/service.go. Soal di-generate & dicek server; kunci
// jawaban cuma dikirim pas kesempatan soal itu habis. Tanpa nyawa.

export type RumusOp = "+" | "-" | "×" | "÷";
export type RumusMode = "operasi" | "angka";

export const OP_LABEL: Record<RumusOp, string> = { "+": "+", "-": "−", "×": "×", "÷": "÷" };

export const MODE_INFO: Record<RumusMode, { title: string; icon: string; desc: string; example: string }> = {
  operasi: {
    title: "Tebak Operasi",
    icon: "🧮",
    desc: "Angkanya udah dikunci. Isi operasinya biar hasilnya pas.",
    example: "4 ? 3 ? 2 = 14  →  4 × 3 + 2",
  },
  angka: {
    title: "Tebak Angka",
    icon: "🔢",
    desc: "Operasinya udah dikunci. Pilih kartu angka buat ngisi slotnya.",
    example: "? × ? + ? = 14, kartu 2 3 4 9  →  4 × 3 + 2",
  },
};

export type RumusLevel = {
  code: string;
  name: string;
  desc: string;
  count: number;
  ops: RumusOp[];
  pool?: number;
  rounds: number;
  maxStars: number;
  bestStars: number;
  played: number;
};

export type RumusModeInfo = { mode: RumusMode; levels: RumusLevel[] };

export type RumusPuzzle = {
  target: number;
  nums?: number[]; // mode operasi
  ops?: RumusOp[]; // mode angka
  pool?: number[]; // mode angka
};

export type RumusStart = {
  sessionId: string;
  mode: RumusMode;
  level: RumusLevel;
  maxTries: number;
  puzzles: RumusPuzzle[];
};

export type RumusAnswer = { round: number; ops?: RumusOp[]; nums?: number[] };

export type RumusCheck = {
  correct: boolean;
  value: string | null; // null = ada pembagian dengan 0
  steps: string[];
  triesLeft: number;
  roundDone: boolean;
  stars: number;
  answer?: { nums: number[]; ops: RumusOp[]; steps: string[] };
  finished: boolean;
  totalStars: number;
  maxStars: number;
  bestStars: number;
};

export function useRumusModesQuery() {
  return useQuery({
    queryKey: ["rumus-modes"],
    queryFn: async () => (await privateApi.get<RumusModeInfo[]>("/app/rumus/modes")).data,
  });
}

export function useStartRumusMutation() {
  return useMutation({
    mutationFn: async (body: { mode: RumusMode; level: string }) =>
      (await privateApi.post<RumusStart>("/app/rumus/sessions", body)).data,
  });
}

export function useCheckRumusMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async ({ sessionId, ...answer }: RumusAnswer & { sessionId: string }) =>
      (await privateApi.post<RumusCheck>(`/app/rumus/sessions/${sessionId}/check`, answer)).data,
    onSuccess: (data) => {
      if (data.finished) queryClient.invalidateQueries({ queryKey: ["rumus-modes"] });
    },
  });
}
