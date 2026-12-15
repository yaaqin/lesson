-- Game Logika "Rumus": soal angka-operasi yang di-generate server
-- (internal/rumussvc). Gak ada bank soal; level ditulis di kode. Gak pakai
-- nyawa, boleh diulang sepuasnya.
--
-- mode:
--   operasi -> angka dikunci, pemain nebak operasinya
--   angka   -> operasi dikunci, pemain ngisi slot pakai kartu angka
-- puzzles: array soal lengkap sama kunci jawaban + progress pemain per soal
-- ({target, nums|ops+pool, answerNums, answerOps, solutions, tries, stars,
-- done}); kuncinya cuma dikirim ke pemain pas kesempatan soal itu habis.
-- stars_total diupdate tiap cek, completed_at diisi pas soal terakhir selesai.

CREATE TABLE rumus_sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    mode VARCHAR(20) NOT NULL CHECK (mode IN ('operasi', 'angka')),
    level_code VARCHAR(50) NOT NULL,
    puzzles JSONB NOT NULL,
    stars_total INT NOT NULL DEFAULT 0,
    max_stars INT NOT NULL,
    started_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    completed_at TIMESTAMPTZ
);

CREATE INDEX idx_rumus_sessions_user_level ON rumus_sessions(user_id, mode, level_code);
