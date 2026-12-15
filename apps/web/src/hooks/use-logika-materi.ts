import { useQuery } from "@tanstack/react-query";
import { privateApi } from "@/lib/http";
import type { MaterialBlock } from "@/hooks/use-course";

// Materi belajar Latihan Logika -- kontrak lihat services/api
// internal/curriculumsvc/logika_materials.go. Materi bebas dibaca; nyawa &
// kunci batch dicek pas challenge-nya dimulai.

export type LogikaMaterialItem = {
  code: string;
  title: string;
  summary: string;
  challengeId: string;
  challengeName: string;
  batchId: string;
  batchName: string;
};

export type LogikaMaterialDetail = LogikaMaterialItem & {
  material: MaterialBlock[];
  prevCode?: string;
  nextCode?: string;
};

export function useLogikaMaterialsQuery() {
  return useQuery({
    queryKey: ["logika-materials"],
    queryFn: async () => (await privateApi.get<LogikaMaterialItem[]>("/app/logika/materials")).data,
  });
}

export function useLogikaMaterialQuery(code: string) {
  return useQuery({
    queryKey: ["logika-material", code],
    queryFn: async () => (await privateApi.get<LogikaMaterialDetail>(`/app/logika/materials/${code}`)).data,
    enabled: !!code,
    retry: false,
  });
}
