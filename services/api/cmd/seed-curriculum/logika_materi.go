package main

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"lesson/api/internal/coursesvc"
)

// ---------- Materi belajar Latihan Logika (migrations/0019) ----------
//
// Satu materi per challenge latihan (bukan ujian) di tier logika, dirujuk
// lewat nama batch + nama challenge di logikaTierSpec (logika_test.go ngecek
// semuanya nyambung). Beda dari soal, materi SELALU ditimpa tiap seed
// (upsert by code) -- isinya cuma teks, gak diedit dari dashboard.
//
// Blok "example": code = soal, output = jawaban + pembahasan singkat
// (apps/web nampilin label "Jawaban"). Angka di contoh dihitung manual; yang
// gampang salah (kurva, Shor) dicek ulang di logika_test.go.
// Isi Batch 1-4 di file ini, Batch 5-6 di logika_materi_kuantum.go.

type lgMateri struct {
	code, batch, challenge string
	title, summary         string
	blocks                 []coursesvc.MaterialBlock
}

type block = coursesvc.MaterialBlock

func mh(text string) block        { return block{Type: "heading", Text: text} }
func mp(text string) block        { return block{Type: "paragraph", Text: text} }
func mtip(text string) block      { return block{Type: "tip", Text: text} }
func ml(items ...string) block    { return block{Type: "list", Items: items} }
func mc(title, code string) block { return block{Type: "code", Title: title, Code: code} }
func mt(headers []string, rows ...[]string) block {
	return block{Type: "table", Headers: headers, Rows: rows}
}
func mx(title, text, soal, jawaban string) block {
	return block{Type: "example", Title: title, Text: text, Code: soal, Output: jawaban}
}

func logikaMateri() []lgMateri {
	return append(logikaMateriDasar(), logikaMateriKuantum()...)
}

// seedLogikaMaterials: dijalanin abis semua challenge ke-seed.
func seedLogikaMaterials(ctx context.Context, pool *pgxpool.Pool) error {
	fmt.Println("Materi Latihan Logika:")
	for order, m := range logikaMateri() {
		var challengeID string
		err := pool.QueryRow(ctx, `
			SELECT c.id FROM challenges c
			JOIN batches b ON b.id = c.batch_id
			JOIN tiers t ON t.id = b.tier_id
			WHERE t.code = 'logika' AND b.name = $1 AND c.name = $2
		`, m.batch, m.challenge).Scan(&challengeID)
		if err != nil {
			return fmt.Errorf("challenge %q / %q: %w", m.batch, m.challenge, err)
		}
		raw, err := json.Marshal(m.blocks)
		if err != nil {
			return err
		}
		if _, err := pool.Exec(ctx, `
			INSERT INTO logika_materials (challenge_id, code, title, summary, order_index, material)
			VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (code) DO UPDATE SET
				challenge_id = EXCLUDED.challenge_id, title = EXCLUDED.title,
				summary = EXCLUDED.summary, order_index = EXCLUDED.order_index,
				material = EXCLUDED.material, updated_at = now()
		`, challengeID, m.code, m.title, m.summary, order, raw); err != nil {
			return fmt.Errorf("materi %s: %w", m.code, err)
		}
		fmt.Printf("  - %s (%d blok)\n", m.title, len(m.blocks))
	}
	return nil
}

const (
	lgBatch1 = "Batch 1 — Pola & Deret"
	lgBatch2 = "Batch 2 — Benar atau Salah"
	lgBatch3 = "Batch 3 — Deduksi"
	lgBatch4 = "Batch 4 — Algoritma"
	lgBatch5 = "Batch 5 — Aritmatika Jam (Modulo)"
	lgBatch6 = "Batch 6 — Kunci Rahasia & Kuantum"
)

func logikaMateriDasar() []lgMateri {
	return []lgMateri{
		// ---------- Batch 1 ----------
		{
			code: "deret-angka", batch: lgBatch1, challenge: "Deret Angka",
			title: "Deret Angka", summary: "Cari aturan yang mengubah satu suku jadi suku berikutnya.",
			blocks: []block{
				mh("Inti deret: cari aturannya"),
				mp("Deret adalah barisan angka yang dibentuk pakai **aturan tetap**. Tugasmu: tebak aturannya dari suku-suku yang kelihatan, lalu pakai aturan itu buat suku berikutnya."),
				mp("Urutan cara ngeceknya, dari yang paling sering keluar:"),
				ml(
					"**Selisih** antar suku. Kalau selisihnya sama terus, itu deret aritmatika.",
					"**Rasio** (dibagi). Kalau tiap suku dikali angka yang sama, itu deret geometri.",
					"**Selisih tingkat dua**. Kalau selisihnya gak sama tapi selisihnya membentuk pola (+1, +2, +3…), tulis selisihnya di bawah lalu lanjutkan pola selisih itu.",
					"**Bilangan khusus**: kuadrat, kubik, prima, faktorial, Fibonacci.",
					"**Selang-seling**: suku ganjil dan suku genap ternyata dua deret berbeda.",
				),
				mt([]string{"Jenis", "Contoh", "Aturan"},
					[]string{"Aritmatika", "3, 7, 11, 15", "+4 terus"},
					[]string{"Geometri", "2, 6, 18, 54", "×3 terus"},
					[]string{"Selisih bertambah", "2, 3, 5, 8, 12", "+1, +2, +3, +4"},
					[]string{"Kuadrat + c", "5, 8, 13, 20", "n² + 4 (1+4, 4+4, 9+4, 16+4)"},
					[]string{"Jumlah dua sebelumnya", "2, 5, 7, 12, 19", "2+5=7, 5+7=12, 7+12=19"},
					[]string{"Selang-seling", "3, 20, 6, 19, 9, 18", "3, 6, 9 (+3) dan 20, 19, 18 (−1)"},
				),
				mh("Contoh soal"),
				mx("Contoh 1 — aritmatika", "Cek selisihnya dulu.", "4, 9, 14, 19, 24, ?", "29\nSelisihnya selalu +5, jadi 24 + 5 = 29."),
				mx("Contoh 2 — geometri", "Selisihnya 3, 6, 12, 24: gak sama, tapi tiap suku dobel suku sebelumnya.", "3, 6, 12, 24, 48, ?", "96\nTiap suku ×2, jadi 48 × 2 = 96."),
				mx("Contoh 3 — selisih tingkat dua", "", "1, 3, 7, 15, 31, ?", "63\nSelisihnya 2, 4, 8, 16 (dobel terus), berikutnya 32. Jadi 31 + 32 = 63.\nCara lain: tiap suku = sebelumnya × 2 + 1."),
				mx("Contoh 4 — selang-seling", "Angkanya naik-turun? Curigai dua deret.", "5, 22, 8, 21, 11, 20, ?", "14\nSuku ke-1, 3, 5: 5, 8, 11 (+3). Suku ke-2, 4, 6: 22, 21, 20 (−1).\nYang ditanya suku ke-7 (ganjil), jadi 11 + 3 = 14."),
				mh("Bilangan khusus yang wajib hafal"),
				mt([]string{"Nama", "Deret"},
					[]string{"Kuadrat", "1, 4, 9, 16, 25, 36, 49, 64, 81, 100"},
					[]string{"Kubik", "1, 8, 27, 64, 125"},
					[]string{"Prima", "2, 3, 5, 7, 11, 13, 17, 19, 23, 29"},
					[]string{"Faktorial", "1, 2, 6, 24, 120"},
					[]string{"Fibonacci", "1, 1, 2, 3, 5, 8, 13, 21"},
				),
				mtip("Jebakan paling sering: deret geometri dikira aritmatika. Kalau angkanya membesar cepat, cek dikali dulu sebelum ditambah."),
			},
		},
		{
			code: "angka-hilang", batch: lgBatch1, challenge: "Angka yang Hilang",
			title: "Angka yang Hilang", summary: "Isi suku yang bolong di tengah deret, lalu cek ke dua sisinya.",
			blocks: []block{
				mh("Caranya sama, arahnya beda"),
				mp("Di soal ini yang disembunyiin suku di tengah, bukan suku terakhir. Caranya tetap: tebak aturan dari suku-suku yang kelihatan, lalu isi yang bolong."),
				mp("Bedanya, jawabanmu harus **cocok ke dua arah**: sama suku sebelumnya DAN suku sesudahnya."),
				mh("Contoh soal"),
				mx("Contoh 1 — aritmatika", "", "7, 12, ?, 22, 27, 32", "17\nSelisihnya +5 (27 → 32), jadi 12 + 5 = 17. Cek: 17 + 5 = 22 ✓"),
				mx("Contoh 2 — geometri", "Di sini jebakannya: rata-rata dua tetangga BUKAN jawabannya.", "3, 6, ?, 24, 48, 96", "12\nTiap suku ×2, jadi 6 × 2 = 12. Cek: 12 × 2 = 24 ✓\nKalau pakai rata-rata (6 + 24) / 2 = 15, salah: 15 × 2 bukan 24."),
				mx("Contoh 3 — kuadrat", "", "4, 9, ?, 25, 36, 49", "16\nSemuanya bilangan kuadrat: 2², 3², ?, 5², 6², 7². Yang hilang 4² = 16.\nRata-rata (9 + 25) / 2 = 17 itu jebakan."),
				mt([]string{"Jenis deret", "Rumus suku yang hilang di antara a dan b"},
					[]string{"Aritmatika", "(a + b) / 2, rata-ratanya"},
					[]string{"Geometri", "a × rasio (atau √(a × b))"},
					[]string{"Kuadrat", "kuadrat dari angka di antara √a dan √b"},
				),
				mtip("Rata-rata tetangga cuma bener buat deret aritmatika. Selalu cek jawabanmu ke suku sesudahnya."),
			},
		},
		{
			code: "pola-huruf", batch: lgBatch1, challenge: "Pola Huruf",
			title: "Pola Huruf", summary: "Ubah huruf jadi angka (A=1 … Z=26), lalu kerjain kayak deret biasa.",
			blocks: []block{
				mh("Huruf = angka"),
				mp("Hampir semua pola huruf jadi gampang kalau tiap huruf diganti posisinya di alfabet. Setelah itu tinggal cari pola deret angkanya."),
				mc("Posisi huruf", "A=1   B=2   C=3   D=4   E=5   F=6   G=7\nH=8   I=9   J=10  K=11  L=12  M=13\nN=14  O=15  P=16  Q=17  R=18  S=19  T=20\nU=21  V=22  W=23  X=24  Y=25  Z=26"),
				mtip("Trik hafalan **EJOTY**: E=5, J=10, O=15, T=20, Y=25. Dari situ tinggal maju/mundur sedikit."),
				mh("Contoh soal"),
				mx("Contoh 1 — lompatan tetap maju", "", "C, F, I, L, ?", "O\nC=3, F=6, I=9, L=12 → +3 terus. Berikutnya 15 = O."),
				mx("Contoh 2 — lompatan tetap mundur", "", "Z, X, V, T, ?", "R\n26, 24, 22, 20 → −2 terus. Berikutnya 18 = R."),
				mx("Contoh 3 — lompatan bertambah", "", "A, B, D, G, K, ?", "P\n1, 2, 4, 7, 11 → lompatannya +1, +2, +3, +4. Berikutnya +5: 16 = P."),
				mx("Contoh 4 — pasangan huruf", "Pecah jadi huruf depan dan huruf belakang.", "AZ, BY, CX, ?", "DW\nHuruf depan maju (A, B, C, D), huruf belakang mundur (Z, Y, X, W)."),
				mh("Pola dari singkatan"),
				mp("Kadang hurufnya bukan pola angka, tapi huruf depan dari sesuatu yang berurutan:"),
				ml(
					"Bulan: **J, F, M, A, M, J, J, A, S, O, N, D** (Januari … Desember)",
					"Hari mulai Senin: **S, S, R, K, J, S, M**",
					"Angka: **S, D, T, E, L, E, T, D, S** (Satu, Dua, Tiga, …)",
				),
				mtip("Kalau lompatan hurufnya gak masuk akal sama sekali, coba pikir singkatan dulu."),
			},
		},
		{
			code: "pola-simbol", batch: lgBatch1, challenge: "Pola Simbol",
			title: "Pola Simbol", summary: "Cari unit yang berulang, lalu pakai sisa bagi buat nentuin posisi.",
			blocks: []block{
				mh("Cari unit yang berulang"),
				mp("Pola simbol biasanya berupa **unit** (2–4 simbol) yang diulang terus. Langkahnya:"),
				ml(
					"Cari unit terpendek yang kalau diulang menghasilkan seluruh pola.",
					"Hitung panjang unitnya (misal 3).",
					"Simbol ke-n = simbol ke-(n mod panjang unit) di dalam unit. Kalau sisanya 0, ambil simbol terakhir unit.",
				),
				mh("Contoh soal"),
				mx("Contoh 1 — unit 3", "", "🔴 🔵 🟢 🔴 🔵 🟢 🔴 ?", "🔵\nUnitnya 🔴 🔵 🟢 (panjang 3). Yang ditanya simbol ke-8. 8 mod 3 = 2 → simbol ke-2 di unit: 🔵."),
				mx("Contoh 2 — unit 4 dengan simbol dobel", "Simbol yang muncul dua kali berturut-turut gampang bikin salah hitung.", "⭐ ⭐ 🔺 🔵 ⭐ ⭐ 🔺 🔵 ⭐ ?", "⭐\nUnitnya ⭐ ⭐ 🔺 🔵 (panjang 4). Simbol ke-10: 10 mod 4 = 2 → simbol ke-2 di unit: ⭐."),
				mx("Contoh 3 — simbol ke-100", "Gak perlu ditulis satu-satu.", "🔴 🔵 🟢 🔴 🔵 🟢 …\nSimbol ke-100 = ?", "🔴\n100 mod 3 = 1 → simbol pertama unit: 🔴.\n(Simbol ke-99: 99 mod 3 = 0 → simbol terakhir unit: 🟢.)"),
				mh("Pola yang tumbuh dan berputar"),
				ml(
					"Jumlahnya bertambah: ▲ | ▲▲ | ▲▲▲ → berikutnya ▲▲▲▲ (+1 tiap langkah).",
					"Jumlahnya dobel: ● | ●● | ●●●● → berikutnya 8 bulatan (×2).",
					"Panah berputar: ← ↑ → ↓ itu putaran searah jarum jam, habis ↓ balik ke ←.",
				),
				mtip("Unit 4 kadang kelihatan kayak unit 2 (mis. 🔴 🔵 🔴 🟢). Cek sampai pola tampil dua kali penuh sebelum yakin."),
			},
		},

		// ---------- Batch 2 ----------
		{
			code: "nilai-kebenaran", batch: lgBatch2, challenge: "Nilai Kebenaran",
			title: "Nilai Kebenaran", summary: "Pernyataan majemuk pakai DAN, ATAU, TIDAK, dan cara ngitung nilainya.",
			blocks: []block{
				mh("Proposisi"),
				mp("Proposisi adalah kalimat yang nilainya pasti **Benar** atau **Salah**. \"Jakarta ibu kota Indonesia\" itu proposisi (Benar). \"Tolong tutup pintunya\" bukan proposisi, karena gak bisa dinilai benar/salah."),
				mp("Proposisi biasanya disingkat huruf (P, Q, R) dan bisa digabung pakai kata hubung:"),
				ml(
					"**TIDAK P** (negasi): kebalikan nilai P.",
					"**P DAN Q** (konjungsi): Benar cuma kalau dua-duanya Benar.",
					"**P ATAU Q** (disjungsi): Benar kalau minimal satu Benar.",
				),
				mt([]string{"P", "Q", "P DAN Q", "P ATAU Q", "TIDAK P"},
					[]string{"Benar", "Benar", "Benar", "Benar", "Salah"},
					[]string{"Benar", "Salah", "Salah", "Benar", "Salah"},
					[]string{"Salah", "Benar", "Salah", "Benar", "Benar"},
					[]string{"Salah", "Salah", "Salah", "Salah", "Benar"},
				),
				mtip("Jalan pintas: **DAN** cukup satu Salah, hasilnya pasti Salah. **ATAU** cukup satu Benar, hasilnya pasti Benar."),
				mh("Urutan ngitung"),
				mp("Kerjakan yang di dalam **kurung dulu**, lalu TIDAK, lalu DAN, terakhir ATAU. Ganti tiap huruf dengan nilainya, lalu sederhanakan selangkah demi selangkah."),
				mh("Contoh soal"),
				mx("Contoh 1", "", "P = Benar, Q = Salah, R = Benar\n(P DAN Q) ATAU R = ?", "Benar\n(Benar DAN Salah) = Salah\nSalah ATAU Benar = Benar"),
				mx("Contoh 2", "", "P = Benar, Q = Salah\nTIDAK (P ATAU Q) = ?", "Salah\nP ATAU Q = Benar ATAU Salah = Benar\nTIDAK Benar = Salah"),
				mx("Contoh 3", "", "P = Benar, Q = Salah\nP DAN (TIDAK Q) = ?", "Benar\nTIDAK Q = TIDAK Salah = Benar\nBenar DAN Benar = Benar"),
				mh("Hukum De Morgan"),
				mp("TIDAK di depan kurung bisa \"dimasukin\", tapi DAN dan ATAU-nya **bertukar**:"),
				mc("", "TIDAK (P DAN Q)  =  (TIDAK P) ATAU (TIDAK Q)\nTIDAK (P ATAU Q)  =  (TIDAK P) DAN (TIDAK Q)"),
			},
		},
		{
			code: "gerbang-logika", batch: lgBatch2, challenge: "Gerbang Logika",
			title: "Gerbang Logika", summary: "AND, OR, NOT, XOR versi angka 1 dan 0, kayak di rangkaian listrik.",
			blocks: []block{
				mh("1 = nyala, 0 = mati"),
				mp("Gerbang logika itu DAN/ATAU/TIDAK versi komputer. Benar ditulis **1**, Salah ditulis **0**. Semua chip di HP dan laptop disusun dari gerbang-gerbang ini."),
				mt([]string{"A", "B", "A AND B", "A OR B", "A XOR B", "NAND", "NOR"},
					[]string{"0", "0", "0", "0", "0", "1", "1"},
					[]string{"0", "1", "0", "1", "1", "1", "0"},
					[]string{"1", "0", "0", "1", "1", "1", "0"},
					[]string{"1", "1", "1", "1", "0", "0", "0"},
				),
				ml(
					"**AND**: 1 kalau semua input 1.",
					"**OR**: 1 kalau minimal satu input 1. Jadi 0 cuma kalau semua input 0.",
					"**NOT**: membalik. NOT 1 = 0, NOT 0 = 1.",
					"**XOR** (exclusive or): 1 kalau kedua input **berbeda**.",
					"**NAND** = NOT (A AND B), **NOR** = NOT (A OR B).",
				),
				mh("Analogi saklar lampu"),
				ml(
					"Dua saklar **seri** (berurutan): lampu nyala kalau dua-duanya ON → AND.",
					"Dua saklar **paralel**: lampu nyala kalau salah satu ON → OR.",
					"Saklar tangga (satu di bawah, satu di atas): tiap salah satu dipencet, lampu berubah → XOR.",
				),
				mh("Contoh soal"),
				mx("Contoh 1", "Hitung yang di dalam kurung dulu.", "A = 1, B = 0, C = 1\nX = (A AND B) OR C\nY = (A XOR B) AND C", "X = 1, Y = 1\nX: (1 AND 0) = 0 → 0 OR 1 = 1\nY: (1 XOR 0) = 1 → 1 AND 1 = 1"),
				mx("Contoh 2", "", "A = 1, B = 1, C = 0\nX = NOT (A AND B)\nY = (A OR B) AND NOT C", "X = 0, Y = 1\nX: A AND B = 1 → NOT 1 = 0\nY: (1 OR 1) = 1, NOT 0 = 1 → 1 AND 1 = 1"),
				mtip("NOT dua kali balik ke semula: NOT (NOT 1) = 1."),
			},
		},
		{
			code: "silogisme-ingkaran", batch: lgBatch2, challenge: "Silogisme & Ingkaran",
			title: "Silogisme & Ingkaran", summary: "Kesimpulan yang PASTI benar, jebakan yang kelihatan benar, dan cara membuat negasi.",
			blocks: []block{
				mh("Silogisme: dari premis ke kesimpulan"),
				mp("Silogisme adalah penarikan kesimpulan dari dua (atau lebih) pernyataan yang dianggap benar, disebut **premis**. Kesimpulan yang sah harus **pasti** benar kalau premisnya benar, bukan cuma \"kayaknya\"."),
				mt([]string{"Pola", "Bentuk", "Kesimpulan"},
					[]string{"Modus ponens", "Jika P maka Q. P terjadi.", "Q ✓"},
					[]string{"Modus tollens", "Jika P maka Q. Q tidak terjadi.", "P tidak terjadi ✓"},
					[]string{"Rantai", "Jika P maka Q. Jika Q maka R.", "Jika P maka R ✓"},
					[]string{"Kategoris", "Semua A adalah B. x adalah A.", "x adalah B ✓"},
				),
				mh("Jebakan yang kelihatan benar"),
				mt([]string{"Bentuk", "Kenapa salah"},
					[]string{"Jika P maka Q. Q terjadi. ∴ P", "Q bisa terjadi karena hal lain. Jalanan basah bisa karena disiram, bukan hujan."},
					[]string{"Jika P maka Q. P tidak terjadi. ∴ Q tidak terjadi", "Sama: Q tetap bisa terjadi lewat jalan lain."},
					[]string{"Semua A adalah B. x adalah B. ∴ x adalah A", "Yang B gak semuanya A. Orang tinggi belum tentu pemain basket."},
				),
				mp("Kalau premisnya gak cukup, jawabannya **\"belum tentu\"**. Pilihan itu sering jadi jawaban yang benar."),
				mh("Contoh soal"),
				mx("Contoh 1 — kategoris", "", "Semua mamalia menyusui.\nPaus adalah mamalia.", "Paus menyusui\n(Semua A adalah B, x adalah A → x adalah B)"),
				mx("Contoh 2 — modus tollens", "", "Jika lampu menyala, listrik mengalir.\nListrik tidak mengalir.", "Lampu tidak menyala\n(Akibatnya gak terjadi → sebabnya pasti gak terjadi)"),
				mx("Contoh 3 — jebakan", "", "Jika Sinta rajin, Sinta juara.\nSinta juara.", "Belum tentu Sinta rajin\n(Sinta bisa juara karena hal lain)"),
				mx("Contoh 4 — \"sebagian\"", "", "Sebagian siswa suka musik.\nSemua yang suka musik suka bernyanyi.", "Sebagian siswa suka bernyanyi\n(Siswa yang suka musik pasti suka bernyanyi, tapi gak bisa disimpulkan semua siswa)"),
				mh("Ingkaran (negasi)"),
				mp("Ingkaran adalah pernyataan yang nilainya **selalu kebalikan** dari pernyataan aslinya. Kalau yang asli Benar, ingkarannya Salah, dan sebaliknya."),
				mt([]string{"Pernyataan", "Ingkaran"},
					[]string{"Semua A adalah B", "Ada A yang bukan B"},
					[]string{"Ada A yang B", "Tidak ada A yang B"},
					[]string{"P dan Q", "Tidak P atau tidak Q"},
					[]string{"P atau Q", "Tidak P dan tidak Q"},
					[]string{"Jika P maka Q", "P dan tidak Q"},
				),
				mx("Contoh 5 — ingkaran \"semua\"", "", "Semua kucing suka ikan.", "Ada kucing yang tidak suka ikan\n(BUKAN \"Semua kucing tidak suka ikan\": cukup satu kucing yang gak suka buat membantah)"),
				mx("Contoh 6 — ingkaran \"jika\"", "", "Jika hari libur, maka toko tutup.", "Hari libur tetapi toko tidak tutup\n(Satu-satunya cara membantah \"jika P maka Q\": P terjadi tapi Q tidak)"),
				mtip("\"Sebagian\" artinya \"ada minimal satu\". Ingkaran \"semua\" itu \"ada yang tidak\", bukan \"semua tidak\"."),
			},
		},

		// ---------- Batch 3 ----------
		{
			code: "urutan-posisi", batch: lgBatch3, challenge: "Urutan & Posisi",
			title: "Urutan & Posisi", summary: "Susun nama dari petunjuk \"lebih … dari\" jadi satu rantai.",
			blocks: []block{
				mh("Ubah semua petunjuk ke satu arah"),
				mp("Petunjuknya sering dicampur: ada \"lebih tinggi\", ada \"lebih pendek\". Langkah pertama: **ubah semua ke satu arah**. \"Citra lebih pendek dari Budi\" sama artinya dengan \"Budi lebih tinggi dari Citra\"."),
				mp("Tulis tiap petunjuk sebagai panah **A > B**, lalu sambungkan jadi satu rantai dari yang paling ke yang paling tidak."),
				mh("Contoh soal"),
				mx("Contoh 1", "", "Andi lebih pendek dari Dewi.\nCitra lebih tinggi dari Dewi.\nCitra lebih pendek dari Budi.\n\nSiapa yang paling tinggi ke-2?", "Citra\nUbah ke \"lebih tinggi\":\n  Dewi > Andi\n  Citra > Dewi\n  Budi > Citra\nRantai: Budi > Citra > Dewi > Andi\nPaling tinggi Budi, ke-2 Citra, paling pendek Andi."),
				mx("Contoh 2 — 5 orang", "", "Eka lebih tua dari Fajar.\nGita lebih muda dari Fajar.\nHana lebih tua dari Eka.\nGita lebih tua dari Andi.\n\nSiapa yang paling muda?", "Andi\nRantai (tua → muda): Hana > Eka > Fajar > Gita > Andi"),
				mtip("Jalan pintas: yang **paling** adalah nama yang gak pernah ada di sisi \"kalah\" (kanan tanda >). Yang **paling tidak** adalah nama yang gak pernah ada di sisi \"menang\"."),
				mtip("Hati-hati sama \"ke-2\": itu posisi kedua dari atas, bukan dari bawah."),
			},
		},
		{
			code: "jujur-bohong", batch: lgBatch3, challenge: "Siapa Jujur, Siapa Bohong",
			title: "Siapa Jujur, Siapa Bohong", summary: "Pakai asumsi, cari kontradiksi, dan trik \"status sama / status beda\".",
			blocks: []block{
				mh("Aturannya"),
				ml(
					"Orang **jujur** selalu bicara benar: pernyataannya pasti Benar.",
					"**Pembohong** selalu bicara bohong: pernyataannya pasti Salah.",
				),
				mp("Caranya: **anggap** seseorang jujur (atau bohong), turunkan akibatnya ke orang lain, lalu cek apakah ada yang bertabrakan (kontradiksi). Kalau tabrakan, anggapanmu salah. Dengan 3 orang cuma ada 8 kemungkinan (2 × 2 × 2), jadi pasti bisa dicek semua."),
				mh("Trik status sama / beda"),
				mt([]string{"A bilang…", "Artinya"},
					[]string{"\"X orang jujur\"", "A dan X statusnya **sama** (dua-duanya jujur atau dua-duanya bohong)"},
					[]string{"\"X pembohong\"", "A dan X statusnya **beda**"},
					[]string{"\"Aku dan X sama-sama jujur, atau sama-sama pembohong\"", "X pasti jujur (apa pun status A)"},
				),
				mp("Kenapa baris terakhir begitu? Kalau A jujur, A dan X memang sama → X jujur. Kalau A bohong, A dan X sebenarnya beda → X jujur juga."),
				mh("Contoh soal"),
				mx("Contoh 1", "", "Andi : \"Budi pembohong.\"\nBudi : \"Citra pembohong.\"\nCitra: \"Andi dan Budi dua-duanya pembohong.\"", "Andi & Citra pembohong\nAnggap Citra jujur → Andi & Budi bohong. Tapi Andi bohong artinya \"Budi pembohong\" salah → Budi jujur. Tabrakan! Jadi Citra pembohong.\nBudi bilang \"Citra pembohong\" → itu benar → Budi jujur.\nAndi bilang \"Budi pembohong\" → itu salah → Andi pembohong.\nCek Citra: \"Andi dan Budi pembohong\" salah (Budi jujur) ✓"),
				mx("Contoh 2", "Pakai trik status.", "Eka : \"Aku dan Gita sama-sama jujur, atau sama-sama pembohong.\"\nFajar: \"Eka orang jujur.\"\nGita : \"Fajar pembohong.\"", "Eka & Fajar pembohong\nPernyataan Eka → Gita pasti jujur.\nGita jujur → \"Fajar pembohong\" benar → Fajar pembohong.\nFajar bilang \"Eka jujur\" → Fajar & Eka statusnya sama → Eka pembohong.\nCek Eka: Eka bohong, Gita jujur, jadi \"sama-sama\" itu salah ✓"),
				mtip("Cari dua orang yang saling tuduh (\"X pembohong\" dan sebaliknya), atau pernyataan yang saling bertentangan. Dari pasangan itu pasti tepat satu yang jujur."),
			},
		},
		{
			code: "teka-teki-hitung", batch: lgBatch3, challenge: "Teka-teki Hitung",
			title: "Teka-teki Hitung", summary: "Jebakan bahasa, soal tiang & potongan, umur, dan ayam-kambing.",
			blocks: []block{
				mh("Baca pelan, jawaban cepat biasanya jebakan"),
				mp("Teka-teki hitung sengaja bikin otak loncat ke jawaban yang \"kerasa bener\". Kebiasaan yang nolong: baca ulang pertanyaannya, lalu **cek jawabanmu balik ke soal**."),
				mh("Contoh soal"),
				mx("Contoh 1 — antrean", "", "Di antrean, kamu di posisi ke-4 dari depan dan ke-4 dari belakang. Berapa orang di antrean?", "7\n3 orang di depanmu + kamu + 3 orang di belakangmu = 7 (bukan 8, karena kamu dihitung dua kali)."),
				mx("Contoh 2 — tiang & potongan", "Jarak vs jumlah titik: selalu beda satu.", "Jalan 20 meter ditanami pohon tiap 5 meter, termasuk di kedua ujungnya. Berapa pohon?\nTali dipotong jadi 6 bagian. Berapa kali dipotong?", "5 pohon dan 5 potongan\nPohon: 20 / 5 = 4 jarak → 4 + 1 = 5 pohon.\nTali: 6 bagian butuh 6 − 1 = 5 kali potong."),
				mx("Contoh 3 — kecepatan kerja", "", "3 kucing menangkap 3 tikus dalam 3 menit. Berapa menit 6 kucing menangkap 6 tikus?", "3 menit\nTiap kucing butuh 3 menit buat 1 tikus. 6 kucing kerja barengan, masing-masing 1 tikus → tetap 3 menit."),
				mx("Contoh 4 — harga selisih", "Jebakan klasik: jawaban cepatnya Rp500.", "Pensil dan penghapus harganya Rp5.500. Pensil Rp5.000 lebih mahal dari penghapus. Berapa harga penghapus?", "Rp250\nPenghapus = h, pensil = h + 5.000.\nh + h + 5.000 = 5.500 → 2h = 500 → h = 250.\nCek: 250 + 5.250 = 5.500 ✓"),
				mh("Rumus jumlah & selisih"),
				mp("Kalau dua angka diketahui **jumlah** dan **selisihnya**: yang besar = (jumlah + selisih) / 2, yang kecil = (jumlah − selisih) / 2."),
				mx("Contoh 5 — umur", "", "Kakak 4 tahun lebih tua dari Adik. Jumlah umur mereka 22 tahun. Berapa umur Kakak?", "13 tahun\nKakak = (22 + 4) / 2 = 13, Adik = (22 − 4) / 2 = 9. Cek: 13 + 9 = 22 ✓"),
				mh("Ayam dan kambing"),
				mp("Anggap **semua ayam** dulu (kaki 2). Kelebihan kakinya pasti dari kambing, tiap kambing nyumbang 2 kaki ekstra."),
				mx("Contoh 6", "", "Ada ayam dan kambing. Totalnya 10 kepala dan 28 kaki. Berapa kambing?", "4 kambing\nKalau semua ayam: 10 × 2 = 20 kaki. Kelebihan 28 − 20 = 8 kaki → 8 / 2 = 4 kambing (dan 6 ayam).\nCek: 6 × 2 + 4 × 4 = 12 + 16 = 28 ✓"),
				mh("Umur kelipatan"),
				mx("Contoh 7", "Tulis persamaannya, lalu selesaikan.", "Umur Ayah sekarang 4 kali umur Budi. 6 tahun lagi, umur Ayah jadi 3 kali umur Budi. Berapa umur Budi sekarang?", "12 tahun\nBudi = b, Ayah = 4b.\n6 tahun lagi: 4b + 6 = 3 × (b + 6) → 4b + 6 = 3b + 18 → b = 12.\nCek: Ayah 48. 6 tahun lagi 54 dan 18, 54 = 3 × 18 ✓"),
				mtip("Ingat: 6 tahun lagi, umur **dua-duanya** nambah 6, bukan cuma salah satu."),
			},
		},

		// ---------- Batch 4 ----------
		{
			code: "robot-grid", batch: lgBatch4, challenge: "Robot di Grid",
			title: "Robot di Grid", summary: "Lacak posisi dan arah robot langkah demi langkah di bidang koordinat.",
			blocks: []block{
				mh("Aturan main"),
				ml(
					"Robot mulai di **(0, 0)** menghadap **Utara**.",
					"Sumbu x ke **Timur** (kanan), sumbu y ke **Utara** (atas).",
					"**MAJU n**: jalan n kotak ke arah yang sedang dihadap.",
					"**KIRI / KANAN**: putar 90° **di tempat**. Posisinya gak berubah.",
				),
				mt([]string{"Hadap", "MAJU 1 mengubah posisi", "Setelah KANAN", "Setelah KIRI"},
					[]string{"Utara", "y + 1", "Timur", "Barat"},
					[]string{"Timur", "x + 1", "Selatan", "Utara"},
					[]string{"Selatan", "y − 1", "Barat", "Timur"},
					[]string{"Barat", "x − 1", "Utara", "Selatan"},
				),
				mp("KANAN = searah jarum jam (Utara → Timur → Selatan → Barat). KIRI kebalikannya."),
				mh("Contoh soal"),
				mx("Contoh 1 — posisi akhir", "Catat posisi & arah tiap baris.", "MAJU 2\nKANAN\nMAJU 3\nKANAN\nMAJU 1\nKIRI\nMAJU 2", "(5, 1), menghadap Timur\nMAJU 2  → (0, 2) Utara\nKANAN   → (0, 2) Timur\nMAJU 3  → (3, 2) Timur\nKANAN   → (3, 2) Selatan\nMAJU 1  → (3, 1) Selatan\nKIRI    → (3, 1) Timur\nMAJU 2  → (5, 1) Timur"),
				mx("Contoh 2 — arah akhir", "Kalau cuma ditanya arah, hitung belokannya aja.", "KANAN\nKANAN\nKIRI\nMAJU 1\nKANAN\nKANAN\nKANAN", "Utara\nKANAN = +1, KIRI = −1: +1 +1 −1 +1 +1 +1 = +4.\n4 kali KANAN = satu putaran penuh → balik ke Utara."),
				mtip("Jebakan paling sering: KIRI/KANAN ketuker, atau lupa kalau arah \"kanan\" tergantung ke mana robot lagi menghadap. Dari Selatan, KANAN itu ke Barat."),
			},
		},
		{
			code: "robot-perulangan", batch: lgBatch4, challenge: "Robot & Perulangan",
			title: "Robot & Perulangan", summary: "ULANGI n KALI: jabarkan, atau cari geseran tiap putaran lalu kalikan.",
			blocks: []block{
				mh("ULANGI n KALI"),
				mp("Perintah yang menjorok di bawah **ULANGI n KALI** dijalankan berurutan, lalu diulang dari atas sampai n kali. Perintah sebelum ULANGI cuma jalan sekali."),
				mp("Dua cara ngerjainnya: **jabarkan** semua perintahnya (aman, tapi panjang), atau cari **geseran tiap putaran** kalau arah robot di akhir putaran sama dengan di awal."),
				mh("Contoh soal"),
				mx("Contoh 1 — persegi", "", "ULANGI 4 KALI:\n  MAJU 2\n  KANAN", "(0, 0), menghadap Utara\nPutaran 1: (0, 2) → hadap Timur\nPutaran 2: (2, 2) → hadap Selatan\nPutaran 3: (2, 0) → hadap Barat\nPutaran 4: (0, 0) → hadap Utara\nRobot jalan membentuk persegi dan balik ke awal."),
				mx("Contoh 2 — belokan yang saling batal", "KIRI lalu KANAN di satu putaran → arah balik lagi, jadi tiap putaran geserannya sama.", "MAJU 1\nULANGI 3 KALI:\n  MAJU 2\n  KIRI\n  MAJU 1\n  KANAN", "(−3, 7), menghadap Utara\nSetelah MAJU 1: (0, 1) hadap Utara.\nSatu putaran: MAJU 2 (y + 2), KIRI → Barat, MAJU 1 (x − 1), KANAN → Utara lagi.\nGeseran tiap putaran (−1, +2). Tiga putaran: (−3, +6).\n(0, 1) + (−3, 6) = (−3, 7)"),
				mx("Contoh 3 — belok tiap putaran", "", "ULANGI 3 KALI:\n  MAJU 3\n  KIRI", "(−3, 0), menghadap Timur\nPutaran 1: (0, 3) → hadap Barat\nPutaran 2: (−3, 3) → hadap Selatan\nPutaran 3: (−3, 0) → hadap Timur"),
				mtip("Kalau dalam satu putaran jumlah KANAN = jumlah KIRI, geseran tiap putaran sama → tinggal dikali n. Kalau gak sama, jabarkan aja, jangan dikali."),
			},
		},
		{
			code: "lacak-algoritma", batch: lgBatch4, challenge: "Lacak Algoritma",
			title: "Lacak Algoritma", summary: "Baca pseudocode dan catat nilai variabel tiap putaran pakai tabel jejak.",
			blocks: []block{
				mh("Membaca pseudocode"),
				mt([]string{"Tulisan", "Artinya"},
					[]string{"`x ← 5`", "isi x dengan 5 (nilai lamanya hilang)"},
					[]string{"`x ← x + 2`", "ambil nilai x sekarang, tambah 2, simpan lagi ke x"},
					[]string{"`ULANGI n KALI:`", "jalankan baris yang menjorok sebanyak n kali"},
					[]string{"`UNTUK i DARI 1 SAMPAI n:`", "ulangi dengan i = 1, 2, …, n"},
					[]string{"`JIKA … / SELAIN ITU:`", "pilih salah satu jalan sesuai syarat"},
					[]string{"`TAMPILKAN x`", "jawaban yang ditanya: nilai x saat itu"},
				),
				mp("Kuncinya **tabel jejak**: satu baris per putaran, catat nilai tiap variabel. Jangan dihitung di kepala sekaligus."),
				mh("Contoh soal"),
				mx("Contoh 1", "", "x ← 3\nULANGI 4 KALI:\n  x ← x × 2 − 1\nTAMPILKAN x", "33\nAwal 3\nPutaran 1: 3 × 2 − 1 = 5\nPutaran 2: 5 × 2 − 1 = 9\nPutaran 3: 9 × 2 − 1 = 17\nPutaran 4: 17 × 2 − 1 = 33"),
				mx("Contoh 2 — percabangan", "", "x ← 6\nULANGI 4 KALI:\n  JIKA x genap:\n    x ← x / 2\n  SELAIN ITU:\n    x ← 3 × x + 1\nTAMPILKAN x", "16\n6 genap → 3\n3 ganjil → 10\n10 genap → 5\n5 ganjil → 16"),
				mx("Contoh 3 — UNTUK", "", "total ← 0\nUNTUK i DARI 1 SAMPAI 7:\n  JIKA i ganjil:\n    total ← total + i\nTAMPILKAN total", "16\nYang ditambahkan cuma i ganjil: 1 + 3 + 5 + 7 = 16"),
				mx("Contoh 4 — tukar nilai", "Urutan baris penting: a ← b dulu, baru b ← c.", "a ← 1\nb ← 2\nULANGI 3 KALI:\n  c ← a + b\n  a ← b\n  b ← c\nTAMPILKAN b", "8\n          c   a   b\nAwal      -   1   2\nPutaran 1 3   2   3\nPutaran 2 5   3   5\nPutaran 3 8   5   8"),
				mtip("Kesalahan paling sering: kelebihan atau kekurangan satu putaran. Hitung baris di tabel jejakmu, harus pas n."),
				mtip("Jalan pintas: 1 + 2 + … + n = n(n + 1) / 2, dan jumlah k bilangan ganjil pertama = k²."),
			},
		},
	}
}
