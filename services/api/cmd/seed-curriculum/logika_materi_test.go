package main

import (
	"fmt"
	"strings"
	"testing"
)

// Tiap challenge latihan (bukan ujian) Latihan Logika harus punya tepat satu
// materi, dan tiap materi harus nunjuk ke challenge yang beneran ada.
func TestLogikaMateriCoversChallenges(t *testing.T) {
	type key struct{ batch, challenge string }
	exists := map[key]bool{}
	for _, b := range logikaTierSpec().batches {
		for _, c := range b.challenges {
			if !c.isExam {
				exists[key{b.name, c.name}] = true
			}
		}
	}
	covered := map[key]bool{}
	codes := map[string]bool{}
	for _, m := range logikaMateri() {
		k := key{m.batch, m.challenge}
		if !exists[k] {
			t.Errorf("materi %s nunjuk challenge yang gak ada: %q / %q", m.code, m.batch, m.challenge)
		}
		if covered[k] {
			t.Errorf("challenge %q punya lebih dari satu materi", m.challenge)
		}
		if codes[m.code] {
			t.Errorf("code materi dobel: %s", m.code)
		}
		if len(m.code) > 50 || len(m.title) > 150 {
			t.Errorf("materi %s: code/title kepanjangan buat kolomnya", m.code)
		}
		if len(m.blocks) == 0 {
			t.Errorf("materi %s kosong", m.code)
		}
		hasExample := false
		for _, bl := range m.blocks {
			if bl.Type == "example" {
				hasExample = true
				if bl.Code == "" || bl.Output == "" {
					t.Errorf("materi %s: contoh %q tanpa soal/jawaban", m.code, bl.Title)
				}
			}
		}
		if !hasExample {
			t.Errorf("materi %s gak punya contoh soal", m.code)
		}
		covered[k], codes[m.code] = true, true
	}
	for k := range exists {
		if !covered[k] {
			t.Errorf("challenge %q / %q belum punya materi", k.batch, k.challenge)
		}
	}
}

// Daftar titik kurva di materi harus sama persis dengan hitungan lgCurvePoints.
func TestLogikaMateriCurvePoints(t *testing.T) {
	var listed string
	for _, m := range logikaMateri() {
		for _, bl := range m.blocks {
			if m.code == "kurva-mainan" && strings.HasPrefix(bl.Title, "17 titik") {
				listed = bl.Code
			}
		}
	}
	pts := lgCurvePoints()
	if len(pts) != 17 {
		t.Fatalf("kurva punya %d titik, materi bilang 17", len(pts))
	}
	for _, p := range pts {
		if !strings.Contains(listed, fmt.Sprintf("(%d, %d)", p.x, p.y)) {
			t.Errorf("titik (%d, %d) gak ada di daftar materi", p.x, p.y)
		}
	}
	for _, c := range [][3]int{{5, 8, 1}, {6, 6, 1}, {6, 11, 1}, {8, 3, 1}, {8, 14, 1}, {0, 0, 0}} {
		if lgOnCurve(c[0], c[1]) != (c[2] == 1) {
			t.Errorf("lgOnCurve(%d, %d) gak sesuai materi", c[0], c[1])
		}
	}
	if (7*7*7+7)%17 != 10 || (8*8*8+7)%17 != 9 {
		t.Error("contoh ruas kanan kurva salah")
	}
}

// Angka di contoh Batch 5-6 yang gampang salah hitung.
func TestLogikaMateriNumbers(t *testing.T) {
	check := func(name string, got, want int) {
		t.Helper()
		if got != want {
			t.Errorf("%s = %d, materi bilang %d", name, got, want)
		}
	}
	check("3^5 mod 7", modPow(3, 5, 7), 5)
	check("5^4 mod 13", modPow(5, 4, 13), 1)
	check("2^8 mod 11", modPow(2, 8, 11), 3)
	check("6^10 mod 11", modPow(6, 10, 11), 1)
	check("periode 2 mod 7", lgOrder(2, 7), 3)
	check("periode 7 mod 15", lgOrder(7, 15), 4)
	check("periode 3 mod 10", lgOrder(3, 10), 4)
	check("periode 2 mod 9", lgOrder(2, 9), 6)
	check("invers 3 mod 7", 3*5%7, 1)
	check("invers 4 mod 11", 4*3%11, 1)
	check("invers 5 mod 13", 5*8%13, 1)
	check("6 ÷ 3 mod 7", 6*5%7, 2)
	check("3^3 mod 7", modPow(3, 3, 7), 6)
	check("2^6 mod 11", modPow(2, 6, 11), 9)
	check("5^3 mod 23", modPow(5, 3, 23), 10)
	check("akar primitif 23", lgPrimitiveRoot(23), 5)
	check("gcd(48, 18)", gcd(48, 18), 6)
	// Shor N = 21, a = 2 dan N = 15, a = 2
	check("periode 2 mod 21", lgOrder(2, 21), 6)
	check("x N=21", modPow(2, 3, 21), 8)
	check("gcd(7, 21)", gcd(7, 21), 7)
	check("gcd(9, 21)", gcd(9, 21), 3)
	check("periode 2 mod 15", lgOrder(2, 15), 4)
	check("x N=15", modPow(2, 2, 15), 4)
	check("periode 4 mod 21", lgOrder(4, 21), 3)
	check("periode 14 mod 15", lgOrder(14, 15), 2)
	// Jam & hari
	check("(20 + 30) mod 24", (20+30)%24, 2)
	check("100 mod 7", 100%7, 2)
	check("146 mod 9", 146%9, 2)
}
