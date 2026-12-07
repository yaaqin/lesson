package main

import (
	"fmt"
	"math/rand/v2"
	"strings"
)

// ---------- Latihan Logika ----------
//
// Tier subject 'logika': latihan nalar dari pola, proposisi, deduksi, algoritma,
// sampai modulo & kriptografi kuantum (batch 5-6, logika_kuantum.go). Mainnya
// persis kayak Kuis Coding -- opsi PG berupa teks
// (option_label), value cuma indeks, jadi semua helper coding.go (codeQ,
// codingChallenge, mixOfCode, pickFixed) dipakai ulang di sini. Prompt yang
// butuh tampilan rapi (deret, pernyataan, perintah robot, pseudocode) ditaruh
// di blok ``` biar dirender monospace.
//
// Semua jawaban procedural dihitung di sini (simulasi / brute force), bukan
// ditulis tangan -- kalau nambah generator, jawaban benarnya harus keluar dari
// hitungan yang sama dengan yang ditampilin di prompt. Lihat logika_test.go.

func logikaTierSpec() tierSpec {
	return tierSpec{
		code: "logika", name: "Latihan Logika", subject: "logika", orderIndex: 11,
		batches: []batchSpec{
			{
				name: "Batch 1 — Pola & Deret",
				challenges: []challengeSpec{
					codingChallenge("Deret Angka", false, 5, 14, 70, 4, 45, lgDeretQs, lgGenDeret),
					codingChallenge("Angka yang Hilang", false, 5, 12, 70, 4, 45, nil, lgGenMissing),
					codingChallenge("Pola Huruf", false, 5, 12, 70, 4, 40, lgHurufQs, lgGenHuruf),
					codingChallenge("Pola Simbol", false, 5, 12, 70, 4, 35, lgSimbolQs, lgGenSimbol),
					codingChallenge("Ujian Batch 1 Logika", true, 10, 30, 70, 4, 450, nil,
						mixOfCode(pickFixed(lgDeretQs, lgHurufQs, lgSimbolQs), lgGenDeret, lgGenMissing, lgGenHuruf, lgGenSimbol)),
				},
			},
			{
				name: "Batch 2 — Benar atau Salah",
				challenges: []challengeSpec{
					codingChallenge("Nilai Kebenaran", false, 5, 12, 70, 4, 50, nil, lgGenKebenaran),
					codingChallenge("Gerbang Logika", false, 5, 12, 70, 4, 50, lgGerbangQs, lgGenGerbang),
					codingChallenge("Silogisme & Ingkaran", false, 5, 13, 70, 4, 60, lgSilogismeQs, nil),
					codingChallenge("Ujian Batch 2 Logika", true, 10, 30, 70, 4, 550, nil,
						mixOfCode(pickFixed(lgGerbangQs, lgSilogismeQs, lgSilogismeQs), lgGenKebenaran, lgGenGerbang)),
				},
			},
			{
				name: "Batch 3 — Deduksi",
				challenges: []challengeSpec{
					codingChallenge("Urutan & Posisi", false, 5, 12, 70, 4, 50, nil, lgGenUrutan),
					codingChallenge("Siapa Jujur, Siapa Bohong", false, 5, 12, 70, 4, 90, nil, lgGenJujurBohong),
					codingChallenge("Teka-teki Hitung", false, 5, 14, 70, 4, 60, lgHitungQs, lgGenHitung),
					codingChallenge("Ujian Batch 3 Logika", true, 10, 30, 70, 4, 700, nil,
						mixOfCode(pickFixed(lgHitungQs), lgGenUrutan, lgGenJujurBohong, lgGenHitung)),
				},
			},
			{
				name: "Batch 4 — Algoritma",
				challenges: []challengeSpec{
					codingChallenge("Robot di Grid", false, 5, 12, 70, 4, 60, nil, lgGenRobot),
					codingChallenge("Robot & Perulangan", false, 5, 12, 70, 4, 70, nil, lgGenRobotLoop),
					codingChallenge("Lacak Algoritma", false, 5, 12, 70, 4, 70, nil, lgGenLacak),
					codingChallenge("Ujian Batch 4 Logika", true, 10, 30, 70, 4, 700, nil,
						mixOfCode(lgGenRobot, lgGenRobotLoop, lgGenLacak)),
				},
			},
			// Batch 5-6: logika_kuantum.go (kriptografi & komputer kuantum).
			{
				name: "Batch 5 — Aritmatika Jam (Modulo)",
				challenges: []challengeSpec{
					codingChallenge("Jam & Sisa Bagi", false, 5, 12, 70, 4, 45, lgModQs, lgGenJam),
					codingChallenge("Pangkat Modulo", false, 5, 12, 70, 4, 60, nil, lgGenPangkatMod),
					codingChallenge("Mencari Periode", false, 5, 12, 70, 4, 75, nil, lgGenPeriode),
					codingChallenge("Invers Modulo", false, 5, 12, 70, 4, 60, nil, lgGenInvers),
					codingChallenge("Ujian Batch 5 Logika", true, 10, 30, 70, 4, 700, nil,
						mixOfCode(pickFixed(lgModQs), lgGenJam, lgGenPangkatMod, lgGenPeriode, lgGenInvers)),
				},
			},
			{
				name: "Batch 6 — Kunci Rahasia & Kuantum",
				challenges: []challengeSpec{
					codingChallenge("Kurva Mainan", false, 5, 12, 70, 4, 60, nil, lgGenKurva),
					codingChallenge("Logaritma Diskret", false, 5, 12, 70, 4, 90, nil, lgGenLogDiskret),
					codingChallenge("Maju Gampang, Mundur Susah", false, 5, 14, 70, 4, 50, lgKuantumQs, lgGenBit),
					codingChallenge("Faktorisasi ala Shor", false, 5, 12, 70, 4, 90, lgShorQs, lgGenShor),
					codingChallenge("Ujian Batch 6 Logika", true, 10, 30, 70, 4, 800, nil,
						mixOfCode(pickFixed(lgKuantumQs, lgShorQs), lgGenKurva, lgGenLogDiskret, lgGenBit, lgGenShor)),
				},
			},
		},
	}
}

// ---------- Batch 1: Pola & Deret ----------

const lgAskNextNum = "Angka berikutnya dari deret ini adalah…"

func lgSeq(n int, f func(i int) int) []int {
	xs := make([]int, n)
	for i := range xs {
		xs[i] = f(i)
	}
	return xs
}

var lgDeretQs = []codeQ{
	{lgAskNextNum, "1, 4, 9, 16, 25, ?", "36", []string{"30", "35", "49"}},
	{lgAskNextNum, "1, 1, 2, 3, 5, 8, ?", "13", []string{"11", "12", "16"}},
	{lgAskNextNum, "2, 3, 5, 7, 11, ?", "13", []string{"12", "14", "15"}},
	{lgAskNextNum, "1, 2, 6, 24, ?", "120", []string{"48", "96", "72"}},
	{lgAskNextNum, "1, 8, 27, 64, ?", "125", []string{"100", "81", "128"}},
	{lgAskNextNum, "100, 50, 25, ?", "12.5", []string{"12", "10", "0"}},
	{lgAskNextNum, "1, 3, 7, 15, 31, ?", "63", []string{"47", "62", "64"}},
}

// lgGenDeret: 6 jenis deret, distraktornya kesalahan yang umum (mis. ngira
// deret aritmatika padahal geometri).
func lgGenDeret() codeQ {
	var terms []int
	var next int
	var wrong []string
	switch rand.IntN(6) {
	case 0: // aritmatika, kadang menurun
		a, d := rand.IntN(20)+1, rand.IntN(9)+2
		if rand.IntN(3) == 0 {
			a, d = rand.IntN(20)+50, -d
		}
		terms = lgSeq(5, func(i int) int { return a + i*d })
		next = a + 5*d
		wrong = []string{itoa(next + d), itoa(next - 1), itoa(next + 1)}
	case 1: // geometri
		a, r := rand.IntN(4)+1, rand.IntN(2)+2
		terms = lgSeq(5, func(i int) int { return a * intPow(r, i) })
		next = a * intPow(r, 5)
		wrong = []string{itoa(terms[4] + (terms[4] - terms[3])), itoa(next * r), itoa(next + r)}
	case 2: // selisihnya bertambah
		a, d, s := rand.IntN(10)+1, rand.IntN(3)+1, rand.IntN(2)+1
		terms = make([]int, 5)
		terms[0] = a
		for i := 1; i < 5; i++ {
			terms[i] = terms[i-1] + d + (i-1)*s
		}
		next = terms[4] + d + 4*s
		wrong = []string{itoa(terms[4] + d + 3*s), itoa(next + s), itoa(next + 1)}
	case 3: // kuadrat + c
		start, c := rand.IntN(4)+1, rand.IntN(5)
		f := func(i int) int { return (start+i)*(start+i) + c }
		terms = lgSeq(5, f)
		next = f(5)
		wrong = []string{itoa(terms[4] + (terms[4] - terms[3])), itoa(next + 1), itoa(next - 2)}
	case 4: // tiap suku = jumlah dua suku sebelumnya
		a, b := rand.IntN(4)+1, rand.IntN(5)+2
		terms = []int{a, b}
		for len(terms) < 6 {
			terms = append(terms, terms[len(terms)-1]+terms[len(terms)-2])
		}
		next = terms[4] + terms[5]
		wrong = []string{itoa(terms[5] + (terms[5] - terms[4])), itoa(terms[5] * 2), itoa(next + 1)}
	default: // dua deret selang-seling
		a, d1 := rand.IntN(10)+1, rand.IntN(4)+2
		b, d2 := rand.IntN(10)+20, -(rand.IntN(3) + 1)
		f := func(i int) int {
			if i%2 == 0 {
				return a + (i/2)*d1
			}
			return b + (i/2)*d2
		}
		terms = lgSeq(7, f)
		next = f(7)
		wrong = []string{itoa(f(8)), itoa(terms[6] + (terms[6] - terms[5])), itoa(next - 1)}
	}
	return codeQ{lgAskNextNum, joinInts(terms) + ", ?", itoa(next), wrong}
}

// lgGenMissing: satu suku di tengah deret disembunyiin.
func lgGenMissing() codeQ {
	var terms []int
	var wrong []string
	hide := rand.IntN(4) + 1
	switch rand.IntN(3) {
	case 0:
		a, d := rand.IntN(30)+1, rand.IntN(12)+3
		terms = lgSeq(6, func(i int) int { return a + i*d })
		wrong = []string{itoa(terms[hide] + d), itoa(terms[hide] - d), itoa(terms[hide] + 1)}
	case 1:
		a, r := rand.IntN(3)+1, rand.IntN(2)+2
		terms = lgSeq(6, func(i int) int { return a * intPow(r, i) })
		avg := (terms[hide-1] + terms[hide+1]) / 2
		wrong = []string{itoa(avg), itoa(terms[hide] * r), itoa(terms[hide] + r)}
	default:
		start := rand.IntN(5) + 1
		terms = lgSeq(6, func(i int) int { return (start + i) * (start + i) })
		avg := (terms[hide-1] + terms[hide+1]) / 2
		wrong = []string{itoa(avg), itoa(terms[hide] + 1), itoa(terms[hide] - 2)}
	}
	answer := terms[hide]
	shown := make([]string, len(terms))
	for i, t := range terms {
		shown[i] = itoa(t)
	}
	shown[hide] = "?"
	return codeQ{"Angka yang hilang (?) dari deret ini adalah…", strings.Join(shown, ", "), itoa(answer), wrong}
}

func lgLetter(i int) string { return string(rune('A' + i)) }

const lgAskNextLetter = "Huruf berikutnya dari pola ini adalah…"

var lgHurufQs = []codeQ{
	{lgAskNextLetter, "A1, B2, C3, D4, ?", "E5", []string{"E4", "F5", "D5"}},
	{"Pola ini dari nama bulan. Huruf berikutnya adalah…", "J, F, M, A, M, ?", "J", []string{"A", "S", "N"}},
	{"Pola ini dari nama hari (mulai Senin). Huruf berikutnya adalah…", "S, S, R, K, J, ?", "S", []string{"M", "R", "K"}},
	{lgAskNextLetter, "Z, Y, X, W, ?", "V", []string{"U", "A", "X"}},
	{lgAskNextLetter, "AB, CD, EF, GH, ?", "IJ", []string{"HI", "IK", "JK"}},
	{lgAskNextLetter, "AZ, BY, CX, DW, ?", "EV", []string{"EW", "FV", "EU"}},
}

// lgGenHuruf: huruf dengan lompatan tetap (maju/mundur) atau lompatan yang
// makin besar.
func lgGenHuruf() codeQ {
	var idx []int
	var next int
	var wrong []int
	switch rand.IntN(3) {
	case 0: // lompatan tetap, maju
		k := rand.IntN(3) + 1
		start := rand.IntN(26 - 5*k)
		idx = lgSeq(5, func(i int) int { return start + i*k })
		next = start + 5*k
		wrong = []int{next + 1, next - 1, next + k}
	case 1: // lompatan tetap, mundur
		k := rand.IntN(3) + 1
		start := 25 - rand.IntN(26-5*k)
		idx = lgSeq(5, func(i int) int { return start - i*k })
		next = start - 5*k
		wrong = []int{next - 1, next + 1, next - k}
	default: // lompatan bertambah 1, 2, 3, ...
		start := rand.IntN(10)
		idx = []int{start}
		for i := 1; i < 5; i++ {
			idx = append(idx, idx[i-1]+i)
		}
		next = idx[4] + 5
		wrong = []int{idx[4] + 4, next + 1, next - 2}
	}
	shown := make([]string, len(idx))
	for i, v := range idx {
		shown[i] = lgLetter(v)
	}
	// Distraktor dedup; yang keluar alfabet/dobel ditambal huruf tetangga.
	wrongStr := []string{}
	seen := map[int]bool{next: true}
	add := func(w int) {
		if w >= 0 && w < 26 && !seen[w] && len(wrongStr) < 3 {
			seen[w] = true
			wrongStr = append(wrongStr, lgLetter(w))
		}
	}
	for _, w := range wrong {
		add(w)
	}
	for off := 1; len(wrongStr) < 3; off++ {
		add(next + off)
		add(next - off)
	}
	return codeQ{lgAskNextLetter, strings.Join(shown, ", ") + ", ?", lgLetter(next), wrongStr}
}

const lgAskNextSymbol = "Simbol berikutnya dari pola ini adalah…"

var lgSimbolQs = []codeQ{
	{"Gambar berikutnya dari pola ini adalah…", "▲ | ▲▲ | ▲▲▲ | ?", "▲▲▲▲", []string{"▲▲", "▲▲▲", "▲▲▲▲▲"}},
	{"Gambar berikutnya dari pola ini adalah…", "● | ●● | ●●●● | ?", "●●●●●●●●", []string{"●●●●●", "●●●●●●", "●●●●"}},
	{lgAskNextSymbol, "← ↑ → ↓ ← ↑ ?", "→", []string{"↓", "←", "↑"}},
	{lgAskNextSymbol, "1 ★ 2 ★★ 3 ★★★ ?", "4", []string{"★★★★", "★", "3"}},
}

var lgSymbols = []string{"🔴", "🔵", "🟢", "🟡", "⭐", "🔺", "⬛", "🟣"}

// lgGenSimbol: unit 2-4 simbol diulang, minimal tampil dua kali penuh.
func lgGenSimbol() codeQ {
	pool := append([]string(nil), lgSymbols...)
	rand.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	used, outside := pool[:3], pool[3:]

	var unit []string
	for {
		n := rand.IntN(3) + 2
		unit = make([]string, n)
		distinct := map[string]bool{}
		for i := range unit {
			unit[i] = used[rand.IntN(len(used))]
			distinct[unit[i]] = true
		}
		// Unit-nya gak boleh semua sama, dan unit 4 gak boleh cuma ulangan unit 2.
		if len(distinct) < 2 || (n == 4 && unit[0] == unit[2] && unit[1] == unit[3]) {
			continue
		}
		break
	}
	shownCount := len(unit)*2 + rand.IntN(len(unit))
	shown := make([]string, shownCount)
	for i := range shown {
		shown[i] = unit[i%len(unit)]
	}
	answer := unit[shownCount%len(unit)]
	// Pas 3 distraktor (toQuestion motong acak kalau lebih), simbol yang
	// muncul di pola didahulukan biar gak ketebak dari "yang ada di pola".
	wrong := []string{}
	inUnit := map[string]bool{}
	for _, s := range unit {
		if s != answer && !inUnit[s] {
			inUnit[s] = true
			wrong = append(wrong, s)
		}
	}
	for _, s := range append(append([]string(nil), used...), outside...) {
		if s != answer && !inUnit[s] && len(wrong) < 3 {
			inUnit[s] = true
			wrong = append(wrong, s)
		}
	}
	return codeQ{lgAskNextSymbol, strings.Join(shown, " ") + " ?", answer, wrong}
}

// ---------- Batch 2: Benar atau Salah ----------

type lgExpr struct {
	text string
	eval func(a, b, c bool) bool
	vars int
}

var lgKebenaranTemplates = []lgExpr{
	{"%s DAN %s", func(a, b, _ bool) bool { return a && b }, 2},
	{"%s ATAU %s", func(a, b, _ bool) bool { return a || b }, 2},
	{"TIDAK %s", func(a, _, _ bool) bool { return !a }, 1},
	{"TIDAK (%s DAN %s)", func(a, b, _ bool) bool { return !(a && b) }, 2},
	{"TIDAK (%s ATAU %s)", func(a, b, _ bool) bool { return !(a || b) }, 2},
	{"%s DAN (TIDAK %s)", func(a, b, _ bool) bool { return a && !b }, 2},
	{"(%s DAN %s) ATAU %s", func(a, b, c bool) bool { return (a && b) || c }, 3},
	{"(%s ATAU %s) DAN %s", func(a, b, c bool) bool { return (a || b) && c }, 3},
}

func lgBenarSalah(v bool) string {
	if v {
		return "Benar"
	}
	return "Salah"
}

// lgRandomExpr: template acak, diisi nama variabel acak (gak dobel).
func lgRandomExpr(names []string, vals map[string]bool) (string, bool) {
	t := lgKebenaranTemplates[rand.IntN(len(lgKebenaranTemplates))]
	perm := rand.Perm(len(names))
	args := make([]any, t.vars)
	in := [3]bool{}
	for i := 0; i < t.vars; i++ {
		args[i] = names[perm[i]]
		in[i] = vals[names[perm[i]]]
	}
	return fmt.Sprintf(t.text, args...), t.eval(in[0], in[1], in[2])
}

// lgGenKebenaran: 4 pernyataan majemuk, tepat 1 yang nilainya sesuai yang
// ditanya (BENAR atau SALAH).
func lgGenKebenaran() codeQ {
	names := []string{"P", "Q", "R"}
	for {
		vals := map[string]bool{}
		given := []string{}
		for _, n := range names {
			vals[n] = rand.IntN(2) == 0
			given = append(given, n+" = "+lgBenarSalah(vals[n]))
		}
		target := rand.IntN(3) != 0 // lebih sering nanya yang BENAR
		var correct string
		wrong := []string{}
		seen := map[string]bool{}
		for tries := 0; tries < 200 && (correct == "" || len(wrong) < 3); tries++ {
			text, v := lgRandomExpr(names, vals)
			if seen[text] {
				continue
			}
			seen[text] = true
			if v == target && correct == "" {
				correct = text
			} else if v != target && len(wrong) < 3 {
				wrong = append(wrong, text)
			}
		}
		if correct == "" || len(wrong) < 3 {
			continue
		}
		return codeQ{
			"Pernyataan mana yang nilainya " + strings.ToUpper(lgBenarSalah(target)) + "?",
			strings.Join(given, "\n"),
			correct, wrong,
		}
	}
}

var lgGerbangTemplates = []lgExpr{
	{"%s AND %s", func(a, b, _ bool) bool { return a && b }, 2},
	{"%s OR %s", func(a, b, _ bool) bool { return a || b }, 2},
	{"NOT %s", func(a, _, _ bool) bool { return !a }, 1},
	{"%s XOR %s", func(a, b, _ bool) bool { return a != b }, 2},
	{"NOT (%s AND %s)", func(a, b, _ bool) bool { return !(a && b) }, 2},
	{"NOT (%s OR %s)", func(a, b, _ bool) bool { return !(a || b) }, 2},
	{"(%s AND %s) OR %s", func(a, b, c bool) bool { return (a && b) || c }, 3},
	{"(%s OR %s) AND NOT %s", func(a, b, c bool) bool { return (a || b) && !c }, 3},
	{"(%s XOR %s) AND %s", func(a, b, c bool) bool { return (a != b) && c }, 3},
}

func lgBit(v bool) string {
	if v {
		return "1"
	}
	return "0"
}

var lgGerbangQs = []codeQ{
	{"Gerbang AND menghasilkan 1 kalau…", "", "Semua input bernilai 1", []string{"Minimal satu input bernilai 1", "Semua input bernilai 0", "Input-nya berbeda"}},
	{"Gerbang OR menghasilkan 0 kalau…", "", "Semua input bernilai 0", []string{"Semua input bernilai 1", "Minimal satu input bernilai 0", "Input-nya berbeda"}},
	{"Gerbang XOR menghasilkan 1 kalau…", "", "Kedua input berbeda", []string{"Kedua input sama", "Kedua input bernilai 1", "Kedua input bernilai 0"}},
	{"Berapa output-nya?", "NOT (NOT 1)", "1", []string{"0", "2", "Error"}},
	{"Ada 2 saklar yang dipasang seri (berurutan) ke satu lampu. Lampu nyala kalau…", "", "Dua saklar sama-sama ON (AND)", []string{"Salah satu saklar ON (OR)", "Dua saklar sama-sama OFF", "Saklar posisinya beda (XOR)"}},
	{"Ada 2 saklar yang dipasang paralel ke satu lampu. Lampu nyala kalau…", "", "Minimal satu saklar ON (OR)", []string{"Dua saklar harus ON (AND)", "Dua saklar sama-sama OFF", "Saklar posisinya beda (XOR)"}},
}

// lgGenGerbang: dua output X & Y dari input A, B, C. Opsinya pas 4
// kombinasi (X, Y), cuma satu yang benar.
func lgGenGerbang() codeQ {
	names := []string{"A", "B", "C"}
	in := map[string]bool{}
	for _, n := range names {
		in[n] = rand.IntN(2) == 0
	}
	build := func() (string, bool) {
		t := lgGerbangTemplates[rand.IntN(len(lgGerbangTemplates))]
		perm := rand.Perm(3)
		args := make([]any, t.vars)
		v := [3]bool{}
		for i := 0; i < t.vars; i++ {
			args[i] = names[perm[i]]
			v[i] = in[names[perm[i]]]
		}
		return fmt.Sprintf(t.text, args...), t.eval(v[0], v[1], v[2])
	}
	xText, x := build()
	yText, y := build()
	for yText == xText {
		yText, y = build()
	}
	label := func(x, y bool) string { return "X = " + lgBit(x) + ", Y = " + lgBit(y) }
	wrong := []string{}
	for _, xx := range []bool{false, true} {
		for _, yy := range []bool{false, true} {
			if xx != x || yy != y {
				wrong = append(wrong, label(xx, yy))
			}
		}
	}
	code := fmt.Sprintf("A = %s, B = %s, C = %s\nX = %s\nY = %s",
		lgBit(in["A"]), lgBit(in["B"]), lgBit(in["C"]), xText, yText)
	return codeQ{"Berapa nilai X dan Y? (1 = nyala, 0 = mati)", code, label(x, y), wrong}
}

const lgAskConclusion = "Kesimpulan yang PASTI benar adalah…"

var lgSilogismeQs = []codeQ{
	{lgAskConclusion, "Semua siswa kelas 6 memakai seragam.\nRina siswa kelas 6.", "Rina memakai seragam", []string{"Rina tidak memakai seragam", "Semua yang memakai seragam siswa kelas 6", "Tidak dapat disimpulkan"}},
	{lgAskConclusion, "Semua burung punya sayap.\nPinguin adalah burung.", "Pinguin punya sayap", []string{"Pinguin bisa terbang", "Semua yang bersayap adalah burung", "Tidak dapat disimpulkan"}},
	{lgAskConclusion, "Semua kucing adalah hewan.\nSemua hewan butuh makan.", "Semua kucing butuh makan", []string{"Semua yang butuh makan adalah kucing", "Sebagian hewan bukan kucing", "Tidak dapat disimpulkan"}},
	{lgAskConclusion, "Semua pemain basket bertubuh tinggi.\nDoni bertubuh tinggi.", "Belum tentu Doni pemain basket", []string{"Doni pasti pemain basket", "Doni pasti bukan pemain basket", "Semua orang tinggi pemain basket"}},
	{lgAskConclusion, "Jika hujan, jalanan basah.\nHari ini hujan.", "Jalanan basah", []string{"Jalanan kering", "Belum tentu jalanan basah", "Besok hujan"}},
	{lgAskConclusion, "Jika hujan, jalanan basah.\nJalanan tidak basah.", "Tidak hujan", []string{"Hujan", "Jalanan basah", "Tidak dapat disimpulkan"}},
	{lgAskConclusion, "Jika hujan, jalanan basah.\nJalanan basah.", "Belum tentu hujan", []string{"Pasti hujan", "Pasti tidak hujan", "Jalanan kering"}},
	{lgAskConclusion, "Jika Andi belajar, Andi lulus.\nJika Andi lulus, Andi dapat hadiah.\nAndi belajar.", "Andi dapat hadiah", []string{"Andi tidak lulus", "Belum tentu Andi dapat hadiah", "Andi tidak dapat hadiah"}},
	{lgAskConclusion, "Tidak ada ikan yang hidup di darat.\nLele adalah ikan.", "Lele tidak hidup di darat", []string{"Lele hidup di darat", "Semua yang hidup di air adalah ikan", "Tidak dapat disimpulkan"}},
	{lgAskConclusion, "Sebagian siswa suka matematika.\nSemua yang suka matematika suka teka-teki.", "Sebagian siswa suka teka-teki", []string{"Semua siswa suka teka-teki", "Semua yang suka teka-teki suka matematika", "Tidak ada siswa yang suka teka-teki"}},
	{"Ingkaran (negasi) dari pernyataan ini adalah…", "Semua siswa hadir.", "Ada siswa yang tidak hadir", []string{"Semua siswa tidak hadir", "Tidak ada siswa yang hadir", "Sebagian siswa hadir"}},
	{"Ingkaran (negasi) dari pernyataan ini adalah…", "Hari ini cerah dan angin bertiup.", "Hari ini tidak cerah atau angin tidak bertiup", []string{"Hari ini tidak cerah dan angin tidak bertiup", "Hari ini cerah atau angin bertiup", "Hari ini tidak cerah dan angin bertiup"}},
	{"Ingkaran (negasi) dari pernyataan ini adalah…", "Jika Budi belajar, maka Budi pintar.", "Budi belajar tetapi tidak pintar", []string{"Jika Budi tidak belajar, maka Budi tidak pintar", "Budi tidak belajar dan pintar", "Jika Budi pintar, maka Budi belajar"}},
}

// ---------- Batch 3: Deduksi ----------

var lgNames = []string{"Andi", "Budi", "Citra", "Dewi", "Eka", "Fajar", "Gita", "Hana"}

func lgPickNames(n int) []string {
	pool := append([]string(nil), lgNames...)
	rand.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	return pool[:n]
}

type lgAttr struct{ more, less, most, least string }

var lgAttrs = []lgAttr{
	{"lebih tinggi dari", "lebih pendek dari", "paling tinggi", "paling pendek"},
	{"lebih tua dari", "lebih muda dari", "paling tua", "paling muda"},
	{"lebih cepat dari", "lebih lambat dari", "paling cepat", "paling lambat"},
	{"lebih berat dari", "lebih ringan dari", "paling berat", "paling ringan"},
}

// lgGenUrutan: urutan total 4-5 orang dari petunjuk pasangan berurutan
// (diacak & kadang dibalik), jadi urutannya pasti unik.
func lgGenUrutan() codeQ {
	n := rand.IntN(2) + 4
	order := lgPickNames(n) // order[0] = "paling" atas
	attr := lgAttrs[rand.IntN(len(lgAttrs))]
	clues := make([]string, n-1)
	for i := 0; i < n-1; i++ {
		if rand.IntN(2) == 0 {
			clues[i] = order[i] + " " + attr.more + " " + order[i+1] + "."
		} else {
			clues[i] = order[i+1] + " " + attr.less + " " + order[i] + "."
		}
	}
	rand.Shuffle(len(clues), func(i, j int) { clues[i], clues[j] = clues[j], clues[i] })

	var ask, answer string
	switch rand.IntN(3) {
	case 0:
		ask, answer = "Siapa yang "+attr.most+"?", order[0]
	case 1:
		ask, answer = "Siapa yang "+attr.least+"?", order[n-1]
	default:
		ask, answer = "Siapa yang "+attr.most+" ke-2?", order[1]
	}
	wrong := []string{}
	for _, nm := range order {
		if nm != answer {
			wrong = append(wrong, nm)
		}
	}
	return codeQ{ask, strings.Join(clues, "\n"), answer, wrong}
}

// Pernyataan di soal jujur-bohong. k[i] = true artinya orang ke-i jujur.
type lgStatement struct {
	text string
	eval func(k [3]bool) bool
}

func lgRandomStatement(speaker int, names []string) lgStatement {
	others := []int{}
	for i := range 3 {
		if i != speaker {
			others = append(others, i)
		}
	}
	j, l := others[rand.IntN(2)], 0
	if j == others[0] {
		l = others[1]
	} else {
		l = others[0]
	}
	switch rand.IntN(6) {
	case 0:
		return lgStatement{names[j] + " orang jujur.", func(k [3]bool) bool { return k[j] }}
	case 1:
		return lgStatement{names[j] + " pembohong.", func(k [3]bool) bool { return !k[j] }}
	case 2:
		return lgStatement{names[j] + " dan " + names[l] + " dua-duanya jujur.", func(k [3]bool) bool { return k[j] && k[l] }}
	case 3:
		return lgStatement{"Minimal satu dari " + names[j] + " dan " + names[l] + " pembohong.", func(k [3]bool) bool { return !k[j] || !k[l] }}
	case 4:
		return lgStatement{"Aku dan " + names[j] + " sama-sama jujur, atau sama-sama pembohong.", func(k [3]bool) bool { return k[speaker] == k[j] }}
	default:
		n := rand.IntN(2) + 1
		return lgStatement{fmt.Sprintf("Di antara kami bertiga, tepat %d orang pembohong.", n), func(k [3]bool) bool {
			liars := 0
			for _, v := range k {
				if !v {
					liars++
				}
			}
			return liars == n
		}}
	}
}

func lgLiarsLabel(k [3]bool, names []string) string {
	liars := []string{}
	for i, v := range k {
		if !v {
			liars = append(liars, names[i])
		}
	}
	switch len(liars) {
	case 0:
		return "Gak ada, semuanya jujur"
	case 3:
		return "Semuanya pembohong"
	case 1:
		return "Cuma " + liars[0]
	default:
		return liars[0] + " & " + liars[1]
	}
}

// lgJujurBohongSolutions: semua kombinasi jujur/bohong yang konsisten (orang
// jujur => pernyataannya benar, pembohong => pernyataannya salah).
func lgJujurBohongSolutions(stmts [3]lgStatement) [][3]bool {
	sols := [][3]bool{}
	for mask := range 8 {
		k := [3]bool{mask&1 != 0, mask&2 != 0, mask&4 != 0}
		ok := true
		for i, s := range stmts {
			if s.eval(k) != k[i] {
				ok = false
				break
			}
		}
		if ok {
			sols = append(sols, k)
		}
	}
	return sols
}

// lgGenJujurBohong: 3 orang, masing-masing 1 pernyataan acak, diulang sampai
// solusinya (dicek brute force 8 kemungkinan) tepat satu.
func lgGenJujurBohong() codeQ {
	names := lgPickNames(3)
	for {
		var stmts [3]lgStatement
		for i := range 3 {
			stmts[i] = lgRandomStatement(i, names)
		}
		sols := lgJujurBohongSolutions(stmts)
		if len(sols) != 1 {
			continue
		}
		answer := lgLiarsLabel(sols[0], names)
		wrong := []string{}
		for _, mask := range rand.Perm(8) {
			k := [3]bool{mask&1 != 0, mask&2 != 0, mask&4 != 0}
			if k != sols[0] {
				wrong = append(wrong, lgLiarsLabel(k, names))
			}
		}
		lines := make([]string, 3)
		for i, s := range stmts {
			lines[i] = fmt.Sprintf("%-6s: \"%s\"", names[i], s.text)
		}
		return codeQ{
			"Orang jujur selalu berkata benar, pembohong selalu berbohong. Siapa saja yang pembohong?",
			strings.Join(lines, "\n"), answer, wrong,
		}
	}
}

var lgHitungQs = []codeQ{
	{"5 mesin bisa bikin 5 mainan dalam 5 menit. Berapa menit yang dibutuhkan 100 mesin untuk bikin 100 mainan?", "", "5", []string{"100", "20", "1"}},
	{"Siput di dasar sumur sedalam 10 meter. Tiap siang naik 3 meter, tiap malam merosot 2 meter. Di hari ke berapa siput sampai di atas?", "", "8", []string{"10", "7", "9"}},
	{"Dalam lomba lari, kamu menyalip pelari di posisi ke-2. Sekarang kamu di posisi ke berapa?", "", "2", []string{"1", "3", "Tidak bisa ditentukan"}},
	{"Ada 3 apel di meja, kamu ambil 2. Berapa apel yang kamu punya?", "", "2", []string{"1", "3", "5"}},
	{"Dalam setahun, berapa bulan yang punya (minimal) 28 hari?", "", "12", []string{"1", "2", "11"}},
	{"Sebatang kayu dipotong jadi 5 bagian. Berapa kali kayu itu dipotong?", "", "4", []string{"5", "6", "3"}},
	{"Pagar sepanjang 10 meter dipasang tiang tiap 2 meter, termasuk di kedua ujungnya. Berapa tiang yang dibutuhkan?", "", "6", []string{"5", "4", "7"}},
	{"Bola dan pemukul harganya Rp11.000. Pemukul Rp10.000 lebih mahal dari bola. Berapa harga bola?", "", "Rp500", []string{"Rp1.000", "Rp1.500", "Rp10.500"}},
	{"Ayah Rani punya 4 anak: Satu, Dua, dan Tiga. Siapa nama anak keempat?", "", "Rani", []string{"Empat", "Nol", "Lima"}},
}

// lgGenHitung: soal cerita yang dipecahin pakai nalar (bisa juga pakai SPLDV).
func lgGenHitung() codeQ {
	switch rand.IntN(3) {
	case 0:
		b, d := rand.IntN(16)+5, rand.IntN(7)+2
		a := b + d
		return codeQ{
			fmt.Sprintf("Kakak %d tahun lebih tua dari Adik. Jumlah umur mereka %d tahun. Berapa umur Kakak?", d, a+b),
			"", itoa(a), []string{itoa(b), itoa((a + b) / 2), itoa(a + b - d)},
		}
	case 1:
		c, g := rand.IntN(10)+3, rand.IntN(9)+2
		return codeQ{
			fmt.Sprintf("Di kandang ada ayam dan kambing. Totalnya %d kepala dan %d kaki. Berapa ekor kambing?", c+g, 2*c+4*g),
			"", itoa(g), []string{itoa(c), itoa((2*c + 4*g) / 4), itoa(c + g)},
		}
	default:
		// ayah = m*b sekarang; t tahun lagi ayah = n*(b+t) => b = t(n-1)/(m-n).
		type mn struct{ m, n int }
		p := []mn{{3, 2}, {4, 3}, {5, 3}}[rand.IntN(3)]
		t := rand.IntN(7) + 4
		b := t * (p.n - 1) / (p.m - p.n)
		return codeQ{
			fmt.Sprintf("Umur Ayah sekarang %d kali umur Budi. %d tahun lagi, umur Ayah jadi %d kali umur Budi. Berapa umur Budi sekarang?", p.m, t, p.n),
			"", itoa(b), []string{itoa(b + t), itoa(p.m * b), itoa(t * p.n)},
		}
	}
}

// ---------- Batch 4: Algoritma ----------

var lgDirNames = []string{"Utara", "Timur", "Selatan", "Barat"}
var lgDirDX = []int{0, 1, 0, -1}
var lgDirDY = []int{1, 0, -1, 0}

// lgRunRobot: mulai di (0, 0) menghadap Utara. swapTurns = simulasi yang
// ketuker KIRI/KANAN (dipakai buat distraktor).
func lgRunRobot(cmds []string, swapTurns bool) (x, y, dir int) {
	for _, c := range cmds {
		switch {
		case c == "KANAN" && !swapTurns, c == "KIRI" && swapTurns:
			dir = (dir + 1) % 4
		case c == "KIRI" && !swapTurns, c == "KANAN" && swapTurns:
			dir = (dir + 3) % 4
		default:
			var n int
			fmt.Sscanf(c, "MAJU %d", &n)
			x += lgDirDX[dir] * n
			y += lgDirDY[dir] * n
		}
	}
	return
}

func lgPos(x, y int) string { return fmt.Sprintf("(%d, %d)", x, y) }

const lgRobotRules = "Robot mulai di (0, 0) menghadap Utara. MAJU n = jalan n kotak ke depan, KIRI/KANAN = putar 90° di tempat. Sumbu x ke Timur, y ke Utara."

// lgRobotQ: tanya posisi akhir atau arah hadap dari daftar perintah (cmds =
// versi yang udah dijabarin, code = yang ditampilin).
func lgRobotQ(cmds []string, code string) codeQ {
	x, y, dir := lgRunRobot(cmds, false)
	if rand.IntN(4) == 0 {
		wrong := []string{}
		for d, name := range lgDirNames {
			if d != dir {
				wrong = append(wrong, name)
			}
		}
		return codeQ{lgRobotRules + " Robot akhirnya menghadap ke mana?", code, lgDirNames[dir], wrong}
	}
	// Distraktor: KIRI/KANAN ketuker, x/y ketuker, salah tanda, meleset 1.
	// Yang kebetulan sama dengan jawaban dibuang toQuestion.
	sx, sy, _ := lgRunRobot(cmds, true)
	wrong := []string{lgPos(sx, sy), lgPos(y, x), lgPos(-x, y), lgPos(x, -y), lgPos(x+1, y), lgPos(x, y+1), lgPos(x-1, y-1)}
	return codeQ{lgRobotRules + " Di mana posisi akhir robot?", code, lgPos(x, y), wrong}
}

func lgRandomMoves(n int) []string {
	cmds := []string{}
	moves := 0
	last := ""
	for len(cmds) < n || moves < 2 {
		var c string
		// Abis belok pasti MAJU; abis MAJU biasanya belok (biar gak MAJU beruntun).
		turned := last == "KIRI" || last == "KANAN"
		if turned || (last == "" && rand.IntN(2) == 0) || (last != "" && rand.IntN(100) < 25) {
			c = fmt.Sprintf("MAJU %d", rand.IntN(3)+1)
			moves++
		} else if rand.IntN(2) == 0 {
			c = "KIRI"
		} else {
			c = "KANAN"
		}
		cmds = append(cmds, c)
		last = c
	}
	return cmds
}

func lgGenRobot() codeQ {
	cmds := lgRandomMoves(rand.IntN(3) + 5)
	return lgRobotQ(cmds, strings.Join(cmds, "\n"))
}

// lgGenRobotLoop: [awal] + ULANGI n KALI { body }.
func lgGenRobotLoop() codeQ {
	prefix := []string{}
	if rand.IntN(2) == 0 {
		prefix = lgRandomMoves(1)
	}
	turn := []string{"KIRI", "KANAN"}[rand.IntN(2)]
	var body []string
	switch rand.IntN(3) {
	case 0:
		body = []string{fmt.Sprintf("MAJU %d", rand.IntN(3)+1), turn}
	case 1:
		body = []string{fmt.Sprintf("MAJU %d", rand.IntN(2)+1), turn, "MAJU 1", turn}
	default:
		body = []string{fmt.Sprintf("MAJU %d", rand.IntN(2)+1), turn, fmt.Sprintf("MAJU %d", rand.IntN(2)+1), map[string]string{"KIRI": "KANAN", "KANAN": "KIRI"}[turn]}
	}
	reps := rand.IntN(3) + 2

	cmds := append([]string(nil), prefix...)
	lines := append([]string(nil), prefix...)
	lines = append(lines, fmt.Sprintf("ULANGI %d KALI:", reps))
	for _, b := range body {
		lines = append(lines, "  "+b)
	}
	for range reps {
		cmds = append(cmds, body...)
	}
	return lgRobotQ(cmds, strings.Join(lines, "\n"))
}

const lgAskTrace = "Apa yang ditampilkan algoritma berikut?"

// lgGenLacak: pseudocode bahasa Indonesia (bukan JS) -- jawaban dihitung
// lewat simulasi yang sama dengan langkah di prompt; distraktor = salah hitung
// jumlah putaran.
func lgGenLacak() codeQ {
	switch rand.IntN(4) {
	case 0:
		type op struct {
			text string
			f    func(int) int
		}
		k := rand.IntN(4) + 2
		ops := []op{
			{"x ← x × 2", func(x int) int { return x * 2 }},
			{fmt.Sprintf("x ← x + %d", k), func(x int) int { return x + k }},
			{"x ← x × 2 − 1", func(x int) int { return x*2 - 1 }},
			{"x ← x × 3 − 2", func(x int) int { return x*3 - 2 }},
		}
		o := ops[rand.IntN(len(ops))]
		s, n := rand.IntN(5)+2, rand.IntN(3)+2
		run := func(n int) int {
			x := s
			for range n {
				x = o.f(x)
			}
			return x
		}
		code := fmt.Sprintf("x ← %d\nULANGI %d KALI:\n  %s\nTAMPILKAN x", s, n, o.text)
		return codeQ{lgAskTrace, code, itoa(run(n)), []string{itoa(run(n - 1)), itoa(run(n + 1)), itoa(run(n) + 1)}}
	case 1:
		s, n := rand.IntN(18)+3, rand.IntN(3)+3
		run := func(n int) int {
			x := s
			for range n {
				if x%2 == 0 {
					x /= 2
				} else {
					x = 3*x + 1
				}
			}
			return x
		}
		code := fmt.Sprintf("x ← %d\nULANGI %d KALI:\n  JIKA x genap:\n    x ← x / 2\n  SELAIN ITU:\n    x ← 3 × x + 1\nTAMPILKAN x", s, n)
		return codeQ{lgAskTrace, code, itoa(run(n)), []string{itoa(run(n - 1)), itoa(run(n + 1)), itoa(run(n) + 2)}}
	case 2:
		n := rand.IntN(6) + 5
		odd := rand.IntN(2) == 0
		word := "genap"
		if odd {
			word = "ganjil"
		}
		run := func(n int) int {
			total := 0
			for i := 1; i <= n; i++ {
				if (i%2 == 1) == odd {
					total += i
				}
			}
			return total
		}
		all := n * (n + 1) / 2
		code := fmt.Sprintf("total ← 0\nUNTUK i DARI 1 SAMPAI %d:\n  JIKA i %s:\n    total ← total + i\nTAMPILKAN total", n, word)
		return codeQ{lgAskTrace, code, itoa(run(n)), []string{itoa(all), itoa(all - run(n)), itoa(run(n - 1))}}
	default:
		a, b, n := rand.IntN(3)+1, rand.IntN(3)+2, rand.IntN(3)+3
		run := func(n int) int {
			x, y := a, b
			for range n {
				x, y = y, x+y
			}
			return y
		}
		code := fmt.Sprintf("a ← %d\nb ← %d\nULANGI %d KALI:\n  c ← a + b\n  a ← b\n  b ← c\nTAMPILKAN b", a, b, n)
		return codeQ{lgAskTrace, code, itoa(run(n)), []string{itoa(run(n - 1)), itoa(run(n + 1)), itoa(run(n) - 1)}}
	}
}
