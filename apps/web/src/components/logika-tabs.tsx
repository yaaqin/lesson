import Link from "next/link";

// Tab di atas halaman Latihan Logika: kerjain soal (/belajar/logika) atau
// belajar materi dulu (/logika/materi). Pindah tab pakai replace biar tombol
// back gak bolak-balik di antara dua tab.
export function LogikaTabs({ active }: { active: "soal" | "belajar" }) {
  const tabs = [
    { key: "soal", href: "/belajar/logika", label: "📝 Kerjakan Soal" },
    { key: "belajar", href: "/logika/materi", label: "📖 Belajar Dulu" },
  ] as const;
  return (
    <div className="grid grid-cols-2 gap-1 rounded-full bg-black/[.05] p-1 dark:bg-white/[.08]">
      {tabs.map((tab) =>
        tab.key === active ? (
          <span
            key={tab.key}
            aria-current="page"
            className="rounded-full bg-white px-4 py-2 text-center text-sm font-semibold text-violet-700 shadow-sm dark:bg-zinc-900 dark:text-violet-300"
          >
            {tab.label}
          </span>
        ) : (
          <Link
            key={tab.key}
            href={tab.href}
            replace
            className="rounded-full px-4 py-2 text-center text-sm font-medium text-zinc-600 transition-colors hover:text-black dark:text-zinc-400 dark:hover:text-zinc-50"
          >
            {tab.label}
          </Link>
        ),
      )}
    </div>
  );
}
