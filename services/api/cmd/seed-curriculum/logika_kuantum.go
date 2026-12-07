package main

import (
	"fmt"
	"math/rand/v2"
)

// ---------- Latihan Logika: Batch 5-6 (kriptografi & komputer kuantum) ----------
//
// Acuan: artikel "Matematika di Balik Kunci Bitcoin: ECDSA, Algoritma Shor,
// dan Kenapa AI Bobol Enkripsi Belum Terjadi"
// (yaaqin.xyz/blog/matematika-ecdsa-algoritma-shor-kuantum-bitcoin). Benang
// merahnya "maju gampang, mundur susah":
//   - Batch 5: aritmatika jam (modulo) -- pondasi semua kunci publik, plus
//     mencari periode a^x mod N, inti algoritma Shor.
//   - Batch 6: versi mini dari soal aslinya -- kurva mainan y² = x³ + 7
//     (mod 17) (kurva Bitcoin secp256k1 tapi p-nya kecil), logaritma diskret,
//     hitung-hitungan bit (percepatan konstanta vs eksponen, Grover √N,
//     paradoks ulang tahun), dan faktorisasi ala Shor dari periode.
// Semua angka dihitung di sini (modPow & gcd dari kampus_1.go / main.go).

// ---------- Batch 5: Aritmatika Jam ----------

var lgDays = []string{"Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu", "Minggu"}

var lgModQs = []codeQ{
	{"Jam dinding (1 sampai 12, lalu balik lagi) adalah contoh aritmatika…", "", "Modulo 12", []string{"Modulo 10", "Modulo 60", "Bukan modulo"}},
	{"Hasil x mod n (n > 0) selalu ada di rentang…", "", "0 sampai n − 1", []string{"1 sampai n", "0 sampai n", "Bisa berapa aja"}},
	{"Kenapa kriptografi suka pakai modulo?", "", "Angkanya \"muter\" di rentang tetap, jadi gampang dihitung maju tapi susah ditelusuri mundur", []string{"Biar hasilnya selalu genap", "Biar komputer gak perlu nyimpen angka sama sekali", "Karena modulo selalu menghasilkan bilangan prima"}},
	{"Di aritmatika mod 7, angka berapa yang sama dengan 7?", "", "0", []string{"7", "1", "6"}},
}

// lgThreeDistinct: ambil 3 kandidat pertama yang unik & beda dari answer.
func lgThreeDistinct(answer string, cands []string) []string {
	seen := map[string]bool{answer: true}
	out := []string{}
	for _, c := range cands {
		if !seen[c] && len(out) < 3 {
			seen[c] = true
			out = append(out, c)
		}
	}
	return out
}

func lgGenJam() codeQ {
	switch rand.IntN(3) {
	case 0:
		h, d := rand.IntN(24), rand.IntN(90)+10
		hh := func(v int) string { return fmt.Sprintf("%02d.00", ((v%24)+24)%24) }
		ans := h + d
		return codeQ{
			fmt.Sprintf("Sekarang jam %02d.00. %d jam lagi jam berapa?", h, d), "",
			hh(ans), lgThreeDistinct(hh(ans), []string{hh(ans + 1), hh(ans - 1), hh(ans + 12), hh(h + d%12), hh(ans + 2)}),
		}
	case 1:
		i, d := rand.IntN(7), rand.IntN(200)+8
		ans := (i + d) % 7
		day := func(v int) string { return lgDays[((v%7)+7)%7] }
		return codeQ{
			fmt.Sprintf("Hari ini %s. %d hari lagi hari apa?", lgDays[i], d), "",
			day(ans), lgThreeDistinct(day(ans), []string{day(ans + 1), day(ans - 1), day(i), day(ans + 2), day(ans + 3)}),
		}
	default:
		a, n := rand.IntN(180)+20, rand.IntN(10)+3
		return codeQ{"Berapa hasilnya?", fmt.Sprintf("%d mod %d", a, n), itoa(a % n), []string{itoa(a / n), itoa((a + 1) % n), itoa(n - a%n)}}
	}
}

func lgGenPangkatMod() codeQ {
	mods := []int{5, 7, 11, 13, 17, 19, 23}
	b, e, m := rand.IntN(6)+2, rand.IntN(4)+3, mods[rand.IntN(len(mods))]
	ans := modPow(b, e, m)
	return codeQ{
		"Hitung sisa baginya (tips: ambil mod di tiap langkah perkalian biar angkanya kecil).",
		fmt.Sprintf("%d^%d mod %d", b, e, m),
		itoa(ans), []string{itoa(b * e % m), itoa(modPow(b, e+1, m)), itoa(modPow(b, e-1, m))},
	}
}

// lgOrder: periode r terkecil (r >= 1) dengan a^r ≡ 1 (mod n). a & n harus
// koprima.
func lgOrder(a, n int) int {
	x := a % n
	for r := 1; ; r++ {
		if x == 1 {
			return r
		}
		x = x * a % n
	}
}

// lgGenPeriode: f(x) = a^x mod N berulang tiap r langkah -- ini persis
// yang dicari komputer kuantum di algoritma Shor (lewat QFT).
func lgGenPeriode() codeQ {
	ns := []int{7, 9, 10, 11, 13, 14, 15, 21}
	for {
		n := ns[rand.IntN(len(ns))]
		a := rand.IntN(n-2) + 2
		if gcd(a, n) != 1 {
			continue
		}
		r := lgOrder(a, n)
		if r < 2 {
			continue
		}
		code := fmt.Sprintf("f(x) = %d^x mod %d\nf(1) = %d, f(2) = %d, f(3) = %d, …", a, n, modPow(a, 1, n), modPow(a, 2, n), modPow(a, 3, n))
		return codeQ{
			"Nilai f(x) bakal berulang. Berulang tiap berapa langkah (periode r)?",
			code, itoa(r), []string{itoa(r + 1), itoa(r * 2), itoa(n - 1), itoa(r - 1)},
		}
	}
}

// lgGenInvers: x dengan a·x ≡ 1 (mod p) -- "pembagian" di dunia modulo,
// dipakai di rumus penjumlahan titik kurva.
func lgGenInvers() codeQ {
	primes := []int{5, 7, 11, 13, 17}
	p := primes[rand.IntN(len(primes))]
	a := rand.IntN(p-2) + 2
	inv := modPow(a, p-2, p)
	return codeQ{
		"Cari x (1 sampai p − 1) supaya perkaliannya sisa 1. Ini cara \"membagi\" di aritmatika modulo.",
		fmt.Sprintf("%d × x ≡ 1 (mod %d)\nx = ?", a, p),
		itoa(inv), []string{itoa(p - a), itoa(p - inv), itoa(inv%(p-1) + 1)},
	}
}

// ---------- Batch 6: Kunci Rahasia & Kuantum ----------

// Kurva mainan y² = x³ + 7 (mod 17): kurva Bitcoin (secp256k1) dengan p kecil.
const lgCurveP = 17

type lgPoint struct {
	x, y int
	inf  bool // titik tak hingga O
}

func lgOnCurve(x, y int) bool {
	p := lgCurveP
	return (y*y)%p == (x*x*x+7)%p
}

func lgCurvePoints() []lgPoint {
	pts := []lgPoint{}
	for x := range lgCurveP {
		for y := range lgCurveP {
			if lgOnCurve(x, y) {
				pts = append(pts, lgPoint{x: x, y: y})
			}
		}
	}
	return pts
}

// lgAdd: penjumlahan titik standar, λ = (y2 − y1)/(x2 − x1) atau
// (3x²)/(2y) kalau P = Q; "/" = kali invers modulo.
func lgAdd(a, b lgPoint) lgPoint {
	p := lgCurveP
	if a.inf {
		return b
	}
	if b.inf {
		return a
	}
	if a.x == b.x && (a.y+b.y)%p == 0 {
		return lgPoint{inf: true}
	}
	var lambda int
	if a == b {
		lambda = 3 * a.x * a.x % p * modPow(2*a.y, p-2, p) % p
	} else {
		lambda = ((b.y-a.y)%p + p) % p * modPow(((b.x-a.x)%p+p)%p, p-2, p) % p
	}
	x3 := ((lambda*lambda-a.x-b.x)%p + 2*p) % p
	y3 := ((lambda*(a.x-x3)-a.y)%p + 2*p) % p
	return lgPoint{x: x3, y: y3}
}

func lgPosP(pt lgPoint) string { return lgPos(pt.x, pt.y) }

// lgRandomOffCurve: titik acak yang BUKAN di kurva (buat distraktor).
func lgRandomOffCurve(exclude map[string]bool) string {
	for {
		x, y := rand.IntN(lgCurveP), rand.IntN(lgCurveP)
		s := lgPos(x, y)
		if !lgOnCurve(x, y) && !exclude[s] {
			return s
		}
	}
}

const lgCurveIntro = "Kurva mainan y² = x³ + 7 (mod 17) — rumusnya sama dengan kurva kunci Bitcoin, cuma p-nya kecil."

func lgGenKurva() codeQ {
	pts := lgCurvePoints()
	switch rand.IntN(3) {
	case 0: // x³ + 7 mod 17
		x := rand.IntN(lgCurveP)
		ans := (x*x*x + 7) % lgCurveP
		return codeQ{lgCurveIntro + " Langkah pertama ngecek titik: hitung ruas kanannya.",
			fmt.Sprintf("x = %d\nx³ + 7 mod 17 = ?", x),
			itoa(ans), []string{itoa((x*x + 7) % lgCurveP), itoa(x * x * x % lgCurveP), itoa((ans + 1) % lgCurveP)}}
	case 1: // y yang cocok untuk x tertentu
		var pt lgPoint
		for pt = pts[rand.IntN(len(pts))]; pt.y == 0; pt = pts[rand.IntN(len(pts))] {
		}
		wrong := []string{}
		for _, y := range rand.Perm(lgCurveP) {
			if !lgOnCurve(pt.x, y) && len(wrong) < 3 {
				wrong = append(wrong, itoa(y))
			}
		}
		return codeQ{lgCurveIntro + " Untuk x berikut, nilai y mana yang bikin (x, y) ada di kurva?",
			fmt.Sprintf("x = %d\ny = ?", pt.x), itoa(pt.y), wrong}
	default: // cermin: (x, y) di kurva => (x, p − y) juga
		var pt lgPoint
		for pt = pts[rand.IntN(len(pts))]; pt.y == 0; pt = pts[rand.IntN(len(pts))] {
		}
		answer := lgPos(pt.x, lgCurveP-pt.y)
		exclude := map[string]bool{answer: true, lgPosP(pt): true}
		wrong := []string{}
		for _, c := range []string{lgPos((lgCurveP-pt.x)%lgCurveP, pt.y), lgPos(pt.y, pt.x), lgPos(pt.x, (pt.y+1)%lgCurveP)} {
			var x, y int
			fmt.Sscanf(c, "(%d, %d)", &x, &y)
			if !lgOnCurve(x, y) && !exclude[c] {
				exclude[c] = true
				wrong = append(wrong, c)
			}
		}
		for len(wrong) < 3 {
			c := lgRandomOffCurve(exclude)
			exclude[c] = true
			wrong = append(wrong, c)
		}
		return codeQ{lgCurveIntro + " Titik P ada di kurva. Titik mana lagi yang PASTI ada di kurva?",
			fmt.Sprintf("P = %s", lgPosP(pt)), answer, wrong}
	}
}

// lgPrimitiveRoot: generator terkecil grup perkalian mod p (orde p − 1), biar
// log diskretnya unik di 1..p−1.
func lgPrimitiveRoot(p int) int {
	for g := 2; ; g++ {
		if lgOrder(g, p) == p-1 {
			return g
		}
	}
}

// lgGenLogDiskret: maju (g^k) gampang, mundur (cari k dari hasilnya) harus
// coba-coba -- versi mini ECDLP.
func lgGenLogDiskret() codeQ {
	primes := []int{11, 13, 17, 19, 23}
	p := primes[rand.IntN(len(primes))]
	g := lgPrimitiveRoot(p)
	k := rand.IntN(p-3) + 2
	h := modPow(g, k, p)
	return codeQ{
		fmt.Sprintf("Cari kunci rahasia k (1 sampai %d). Ngitung maju g^k gampang, tapi nyari k dari hasilnya harus coba-coba — versi mini soal yang bikin kunci Bitcoin aman.", p-1),
		fmt.Sprintf("%d^k mod %d = %d\nk = ?", g, p, h),
		itoa(k), []string{itoa(k + 1), itoa(k - 1), itoa(p - 1 - k), itoa(h)},
	}
}

var lgKuantumQs = []codeQ{
	{"Di ECDSA, kunci publik Q dihitung dari kunci privat k dengan cara…", "", "Q = k·G (G dijumlahkan ke dirinya sendiri k kali)", []string{"Q = k + G", "Q = G / k", "Q = hash(k) saja, tanpa kurva"}},
	{"Kenapa kunci privat Bitcoin susah dibobol komputer biasa?", "", "Nyari k dari Q (logaritma diskret) butuh sekitar 2^128 langkah", []string{"Karena kunci publiknya dirahasiakan", "Karena rumus kurvanya rahasia", "Karena komputer gak bisa ngitung modulo"}},
	{"Algoritma Shor di komputer kuantum mengubah soal logaritma diskret jadi soal…", "", "Mencari periode (pola berulang) sebuah fungsi", []string{"Mencoba semua kunci satu per satu", "Mengurutkan bilangan", "Menebak password dari kamus"}},
	{"Algoritma Grover mempercepat pencarian dari N langkah jadi sekitar…", "", "√N langkah", []string{"log N langkah", "N/2 langkah", "1 langkah"}},
	{"Kenapa AES-256 dan SHA-256 dianggap masih aman dari komputer kuantum?", "", "Grover cuma motong kekuatannya jadi sekitar 128 bit", []string{"Shor gak bisa jalan di komputer kuantum", "Karena keduanya gak pakai matematika", "Karena kuncinya ganti tiap detik"}},
	{"Komputer 1.000× lebih cepat (≈ 2^10) bikin soal 2^128 langkah jadi…", "", "2^118 langkah — masih kebesaran", []string{"2^12,8 langkah", "Langsung kebobol", "2^1128 langkah"}},
	{"Pollard rho (algoritma klasik terbaik buat ECDLP) memanfaatkan ide…", "", "Paradoks ulang tahun: tabrakan muncul setelah sekitar √n langkah", []string{"Mencoba semua kunci sekaligus", "Superposisi qubit", "Membagi kurva jadi dua"}},
	{"Kriptografi post-quantum (ML-KEM, ML-DSA) pakai matematika apa?", "", "Lattice (Learning With Errors) yang gak punya pola periode", []string{"Kurva eliptik yang lebih besar", "Faktorisasi bilangan prima", "Logaritma diskret mod p"}},
	{"Mode hybrid (mis. X25519MLKEM768) cuma bisa dibobol kalau…", "", "Bagian klasik DAN bagian post-quantum dua-duanya jebol", []string{"Salah satu bagian jebol", "Bagian klasiknya jebol", "Komputer kuantum dinyalakan"}},
}

func lgGenBit() codeQ {
	switch rand.IntN(5) {
	case 0:
		ns := []int{64, 80, 128, 256}
		speeds := []struct {
			label string
			bits  int
		}{{"1.000×", 10}, {"1 juta×", 20}, {"1 miliar×", 30}}
		n, s := ns[rand.IntN(len(ns))], speeds[rand.IntN(len(speeds))]
		return codeQ{
			fmt.Sprintf("Membobol sebuah kunci butuh 2^%d langkah. Komputer baru %s (≈ 2^%d) lebih cepat. Sisa kerjanya setara 2^berapa langkah?", n, s.label, s.bits),
			"", itoa(n - s.bits), []string{itoa(n / 2), itoa(n - 2*s.bits), itoa(n)},
		}
	case 1:
		n := []int{64, 128, 192, 256}[rand.IntN(4)]
		return codeQ{
			fmt.Sprintf("Grover mempercepat pencarian dari N jadi √N. Kunci simetris %d bit (2^%d kemungkinan) jadi setara berapa bit?", n, n),
			"", itoa(n / 2), []string{itoa(n), itoa(n / 4), itoa(n - 10)},
		}
	case 2:
		n := rand.IntN(8) + 3
		return codeQ{
			fmt.Sprintf("%d qubit dalam superposisi bisa mewakili berapa keadaan sekaligus?", n),
			"", itoa(1 << n), []string{itoa(2 * n), itoa(n * n), itoa(1 << (n - 1))},
		}
	case 3:
		n := []int{40, 64, 128, 256}[rand.IntN(4)]
		return codeQ{
			fmt.Sprintf("Ada 2^%d titik. Pakai paradoks ulang tahun, tabrakan pertama muncul sekitar √ dari itu. Berapa 2^?", n),
			"", itoa(n / 2), []string{itoa(n), itoa(n / 4), itoa(n - 1)},
		}
	default:
		n := []int{8, 16, 32, 64, 128, 256}[rand.IntN(6)]
		return codeQ{
			fmt.Sprintf("Kunci privat dipilih acak dari 2^%d kemungkinan. Kalau dicoba satu per satu, rata-rata ketemu setelah 2^berapa percobaan?", n),
			"", itoa(n - 1), []string{itoa(n), itoa(n / 2), itoa(n - 2)},
		}
	}
}

var lgShorQs = []codeQ{
	{"Dalam algoritma Shor, bagian yang BENERAN butuh komputer kuantum adalah…", "", "Mencari periode r (lewat Quantum Fourier Transform)", []string{"Menghitung gcd", "Memilih angka a secara acak", "Mengecek hasil faktornya"}},
	{"N = 15, a = 7, periode r = 4. Karena 7² mod 15 = 4, faktor 15 bisa didapat dari…", "", "gcd(4 − 1, 15) = 3 dan gcd(4 + 1, 15) = 5", []string{"gcd(7, 15) = 1 dan 15 / 1 = 15", "4 × 15 = 60", "7 + 4 = 11"}},
	{"Kalau periode r yang ketemu ternyata ganjil, Shor ngapain?", "", "Pilih a lain lalu ulangi", []string{"Langsung nyerah", "Pakai r + 1", "Faktor N pasti r"}},
}

var lgShorNs = []int{15, 21, 33, 35, 39, 51, 55, 57, 65, 69, 77, 85, 87, 91, 93, 95}

// lgShorCase: (N, a, r, x = a^(r/2) mod N) yang valid buat Shor: r genap dan
// x ≠ N − 1, jadi gcd(x ± 1, N) pasti faktor sejati. r <= 6 & a <= 20 biar
// a^(r/2) mod N masih kehitung manual dalam waktu soal.
func lgShorCase() (n, a, r, x int) {
	for {
		n = lgShorNs[rand.IntN(len(lgShorNs))]
		a = rand.IntN(19) + 2
		if a >= n-1 || gcd(a, n) != 1 {
			continue
		}
		r = lgOrder(a, n)
		if r%2 != 0 || r > 6 {
			continue
		}
		x = modPow(a, r/2, n)
		if x == n-1 {
			continue
		}
		return
	}
}

func lgGenShor() codeQ {
	n, a, r, x := lgShorCase()
	sign, f, other := "−", gcd(x-1, n), gcd(x+1, n)
	if rand.IntN(2) == 0 {
		sign, f, other = "+", other, f
	}
	code := fmt.Sprintf("N = %d, a = %d\nperiode r = %d   ← ditemukan komputer kuantum\nx = a^(r/2) mod N\nfaktor = gcd(x %s 1, N)", n, a, r, sign)
	return codeQ{
		"Lanjutkan algoritma Shor secara manual. Berapa hasil gcd-nya?",
		code, itoa(f), []string{itoa(other), itoa(x), itoa(r)},
	}
}
