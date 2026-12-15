-- Materi belajar Latihan Logika: satu materi per challenge latihan (bukan
-- ujian) di tier 'logika'. Dibaca di apps/web /logika/materi, tombol
-- "Kerjakan soal" langsung ke halaman challenge-nya, jadi nyawa & kunci
-- batch tetap dicek pas mulai challenge, kayak biasa.
--
-- material: array blok konten, bentuknya sama dengan course_levels.material
-- (heading / paragraph / code / example / tip / list / table, lihat
-- MaterialBlock di internal/coursesvc/types.go), dirender pakai komponen yang
-- sama di apps/web.
--
-- Diisi cmd/seed-logika-materi (upsert by code, aman dijalanin ulang).

CREATE TABLE logika_materials (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    challenge_id UUID NOT NULL UNIQUE REFERENCES challenges(id) ON DELETE CASCADE,
    code VARCHAR(50) UNIQUE NOT NULL,
    title VARCHAR(150) NOT NULL,
    summary TEXT NOT NULL DEFAULT '',
    order_index INT NOT NULL DEFAULT 0,
    material JSONB NOT NULL DEFAULT '[]',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
