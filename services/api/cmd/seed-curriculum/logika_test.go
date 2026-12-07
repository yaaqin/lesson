package main

import (
	"strings"
	"testing"
)

// Bank soal Latihan Logika digenerate acak, jadi dicek berkali-kali: tiap
// soal harus punya opsi pas sebanyak optionCount, label unik, dan tepat satu
// yang benar; bank harus penuh.
func TestLogikaTierBanks(t *testing.T) {
	for run := range 30 {
		tier := logikaTierSpec()
		for _, b := range tier.batches {
			for _, c := range b.challenges {
				if len(c.questions) < c.questionCountRequired {
					t.Fatalf("run %d, %q: bank %d < required %d", run, c.name, len(c.questions), c.questionCountRequired)
				}
				for _, q := range c.questions {
					if len(q.options) != c.optionCount {
						t.Fatalf("%q: %d opsi (mau %d) di soal:\n%s", c.name, len(q.options), c.optionCount, q.prompt)
					}
					correct := 0
					labels := map[string]bool{}
					for _, o := range q.options {
						if o.label == "" {
							t.Fatalf("%q: opsi tanpa label di soal:\n%s", c.name, q.prompt)
						}
						if labels[o.label] {
							t.Fatalf("%q: label dobel %q di soal:\n%s", c.name, o.label, q.prompt)
						}
						labels[o.label] = true
						if o.isCorrect {
							correct++
						}
					}
					if correct != 1 {
						t.Fatalf("%q: %d jawaban benar di soal:\n%s", c.name, correct, q.prompt)
					}
				}
			}
		}
	}
}

// Bank latihan (bukan ujian) diharapkan penuh sesuai bankSize di spec --
// kalau generator kurang variatif, bank-nya bakal kurang dari ini.
func TestLogikaPracticeBanksFull(t *testing.T) {
	want := map[string]int{
		"Deret Angka": 14, "Angka yang Hilang": 12, "Pola Huruf": 12, "Pola Simbol": 12,
		"Nilai Kebenaran": 12, "Gerbang Logika": 12, "Silogisme & Ingkaran": 13,
		"Urutan & Posisi": 12, "Siapa Jujur, Siapa Bohong": 12, "Teka-teki Hitung": 14,
		"Robot di Grid": 12, "Robot & Perulangan": 12, "Lacak Algoritma": 12,
		"Jam & Sisa Bagi": 12, "Pangkat Modulo": 12, "Mencari Periode": 12, "Invers Modulo": 12,
		"Kurva Mainan": 12, "Logaritma Diskret": 12, "Maju Gampang, Mundur Susah": 14, "Faktorisasi ala Shor": 12,
	}
	for run := range 10 {
		for _, b := range logikaTierSpec().batches {
			for _, c := range b.challenges {
				n, ok := want[c.name]
				if c.isExam {
					n, ok = 30, true
				}
				if !ok {
					t.Fatalf("challenge %q belum ada di daftar test", c.name)
				}
				if len(c.questions) != n {
					t.Errorf("run %d, %q: bank %d soal, mau %d", run, c.name, len(c.questions), n)
				}
			}
		}
	}
}

func TestJujurBohongUnique(t *testing.T) {
	for range 500 {
		q := lgGenJujurBohong()
		names := []string{}
		for _, line := range strings.Split(q.code, "\n") {
			names = append(names, strings.TrimSpace(strings.SplitN(line, ":", 2)[0]))
		}
		if len(names) != 3 {
			t.Fatalf("mau 3 pernyataan, dapet:\n%s", q.code)
		}
	}
	// Contoh klasik: A bilang "B pembohong", B bilang "A dan C dua-duanya
	// jujur"... dicek langsung lewat solver.
	names := []string{"Andi", "Budi", "Citra"}
	stmts := [3]lgStatement{
		{"Budi pembohong.", func(k [3]bool) bool { return !k[1] }},
		{"Citra pembohong.", func(k [3]bool) bool { return !k[2] }},
		{"Andi dan Budi dua-duanya pembohong.", func(k [3]bool) bool { return !k[0] && !k[1] }},
	}
	sols := lgJujurBohongSolutions(stmts)
	if len(sols) != 1 || lgLiarsLabel(sols[0], names) != "Andi & Citra" {
		t.Fatalf("solusi salah: %v", sols)
	}
}

func TestRobot(t *testing.T) {
	x, y, dir := lgRunRobot([]string{"MAJU 2", "KANAN", "MAJU 3", "KANAN", "MAJU 1", "KIRI"}, false)
	if x != 3 || y != 1 || dir != 1 {
		t.Fatalf("dapet (%d, %d) arah %d, mau (3, 1) arah 1 (Timur)", x, y, dir)
	}
}

// Kurva mainan di artikel acuan: y² = x³ + 7 (mod 17) punya 17 titik + O,
// dan G = (15, 13) berorde 18 (nG = O pertama kali di n = 18).
func TestKurvaMainan(t *testing.T) {
	if n := len(lgCurvePoints()); n != 17 {
		t.Fatalf("mau 17 titik (tanpa O), dapet %d", n)
	}
	g := lgPoint{x: 15, y: 13}
	acc := g
	for n := 1; ; n++ {
		if acc.inf {
			if n != 18 {
				t.Fatalf("orde G = %d, mau 18", n)
			}
			break
		}
		if !lgOnCurve(acc.x, acc.y) {
			t.Fatalf("%dG = %v keluar dari kurva", n, acc)
		}
		acc = lgAdd(acc, g)
	}
}

func TestShorCase(t *testing.T) {
	for range 500 {
		n, a, r, x := lgShorCase()
		if modPow(a, r, n) != 1 || r%2 != 0 {
			t.Fatalf("periode salah: N=%d a=%d r=%d", n, a, r)
		}
		f1, f2 := gcd(x-1, n), gcd(x+1, n)
		if f1 <= 1 || f1 >= n || f2 <= 1 || f2 >= n || f1*f2 != n {
			t.Fatalf("faktor salah: N=%d a=%d r=%d x=%d -> %d, %d", n, a, r, x, f1, f2)
		}
	}
	// Contoh klasik: N = 15, a = 7.
	if r := lgOrder(7, 15); r != 4 {
		t.Fatalf("orde 7 mod 15 = %d, mau 4", r)
	}
}
