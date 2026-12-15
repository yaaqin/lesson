package rumussvc

import (
	"fmt"
	"math/rand/v2"
	"strings"
)

// Mesin game "Rumus" (Logika): rumus deret angka-operasi dihitung pakai urutan
// operasi beneran (× ÷ duluan, kiri ke kanan, baru + −). Hitungannya pakai
// pecahan biar 7 ÷ 2 × 2 tetap pas 7 (gak kena error float).

type Op string

const (
	Add Op = "+"
	Sub Op = "-"
	Mul Op = "×"
	Div Op = "÷"
)

func (o Op) valid() bool { return o == Add || o == Sub || o == Mul || o == Div }

func (o Op) label() string {
	if o == Sub {
		return "−"
	}
	return string(o)
}

type frac struct{ n, d int64 }

func gcd(a, b int64) int64 {
	if a < 0 {
		a = -a
	}
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func mkFrac(n, d int64) frac {
	if d < 0 {
		n, d = -n, -d
	}
	g := gcd(n, d)
	if g == 0 {
		g = 1
	}
	return frac{n / g, d / g}
}

func apply(a frac, op Op, b frac) (frac, bool) {
	switch op {
	case Add:
		return mkFrac(a.n*b.d+b.n*a.d, a.d*b.d), true
	case Sub:
		return mkFrac(a.n*b.d-b.n*a.d, a.d*b.d), true
	case Mul:
		return mkFrac(a.n*b.n, a.d*b.d), true
	case Div:
		if b.n == 0 {
			return frac{}, false
		}
		return mkFrac(a.n*b.d, a.d*b.n), true
	}
	return frac{}, false
}

func (f frac) String() string {
	n := f.n
	sign := ""
	if n < 0 {
		sign, n = "−", -n
	}
	if f.d == 1 {
		return fmt.Sprintf("%s%d", sign, n)
	}
	return fmt.Sprintf("%s%d/%d", sign, n, f.d)
}

func render(vals []frac, ops []Op) string {
	var b strings.Builder
	for i, v := range vals {
		s := v.String()
		if i > 0 {
			if v.n < 0 {
				s = "(" + s + ")"
			}
			b.WriteString(" " + ops[i-1].label() + " ")
		}
		b.WriteString(s)
	}
	return b.String()
}

type evalResult struct {
	value      frac
	ok         bool // false = ada pembagian dengan 0
	allInteger bool // semua hasil antara bilangan bulat
	nonNeg     bool // gak ada hasil antara yang negatif
	steps      []string
}

// evaluate ngitung satu operasi per langkah: × ÷ paling kiri duluan, kalau
// gak ada baru + − paling kiri. withSteps=false buat brute force (tanpa string).
func evaluate(nums []int, ops []Op, withSteps bool) evalResult {
	vals := make([]frac, len(nums))
	for i, n := range nums {
		vals[i] = frac{int64(n), 1}
	}
	rest := append([]Op(nil), ops...)
	res := evalResult{allInteger: true, nonNeg: true}
	if withSteps {
		res.steps = []string{render(vals, rest)}
	}
	for len(rest) > 0 {
		i := 0
		for j, o := range rest {
			if o == Mul || o == Div {
				i = j
				break
			}
		}
		v, ok := apply(vals[i], rest[i], vals[i+1])
		if !ok {
			return res
		}
		if v.d != 1 {
			res.allInteger = false
		}
		if v.n < 0 {
			res.nonNeg = false
		}
		vals = append(vals[:i+1], vals[i+2:]...)
		vals[i] = v
		rest = append(rest[:i], rest[i+1:]...)
		if withSteps {
			res.steps = append(res.steps, render(vals, rest))
		}
	}
	res.value, res.ok = vals[0], true
	return res
}

func hits(r evalResult, target int) bool {
	return r.ok && r.value.d == 1 && r.value.n == int64(target)
}

// --- Mode tebak operasi: angka dikunci, cari operasinya ---

func eachOps(allowed []Op, slots int, fn func([]Op)) {
	cur := make([]Op, slots)
	var rec func(int)
	rec = func(i int) {
		if i == slots {
			fn(cur)
			return
		}
		for _, o := range allowed {
			cur[i] = o
			rec(i + 1)
		}
	}
	rec(0)
}

func countOpSolutions(nums []int, allowed []Op, target int) int {
	count := 0
	eachOps(allowed, len(nums)-1, func(ops []Op) {
		if hits(evaluate(nums, ops, false), target) {
			count++
		}
	})
	return count
}

// --- Mode tebak angka: operasi dikunci, isi slot pakai kartu angka ---

// countNumSolutions: berapa susunan kartu (tiap kartu sekali pakai) yang
// hasilnya pas target. Berhenti kalau udah lewat limit.
func countNumSolutions(pool []int, ops []Op, target, limit int) int {
	slots := len(ops) + 1
	used := make([]bool, len(pool))
	cur := make([]int, slots)
	count := 0
	var rec func(int)
	rec = func(i int) {
		if count > limit {
			return
		}
		if i == slots {
			if hits(evaluate(cur, ops, false), target) {
				count++
			}
			return
		}
		for j, n := range pool {
			if used[j] {
				continue
			}
			used[j] = true
			cur[i] = n
			rec(i + 1)
			used[j] = false
		}
	}
	rec(0)
	return count
}

// usesPool: nums cuma boleh pakai kartu yang ada, tiap kartu sekali.
func usesPool(nums, pool []int) bool {
	left := map[int]int{}
	for _, n := range pool {
		left[n]++
	}
	for _, n := range nums {
		if left[n] == 0 {
			return false
		}
		left[n]--
	}
	return true
}

// --- Generator ---

type puzzle struct {
	Target     int   `json:"target"`
	Nums       []int `json:"nums,omitempty"` // operasi: angka terkunci
	Ops        []Op  `json:"ops,omitempty"`  // angka: operasi terkunci
	Pool       []int `json:"pool,omitempty"` // angka: kartu yang bisa dipilih
	AnswerNums []int `json:"answerNums"`
	AnswerOps  []Op  `json:"answerOps"`
	Solutions  int   `json:"solutions"`
	// progress pemain di soal ini
	Tries int  `json:"tries"`
	Stars int  `json:"stars"`
	Done  bool `json:"done"`
}

func randIn(r *rand.Rand, min, max int) int { return min + r.IntN(max-min+1) }

func randOps(r *rand.Rand, l Level) []Op {
	ops := make([]Op, l.Count-1)
	for i := range ops {
		ops[i] = l.Ops[r.IntN(len(l.Ops))]
	}
	return ops
}

// fair: syarat jawaban yang dipakai generator -- level yang punya × / ÷ wajib
// kepake minimal sekali, gak ada ×1 / ÷1 (operasi yang gak ngapa-ngapain),
// semua langkah bulat & gak negatif, hasil 0..999.
func fair(l Level, nums []int, ops []Op) (int, bool) {
	hasMulDiv := false
	for i, o := range ops {
		if o == Mul || o == Div {
			hasMulDiv = true
			if nums[i+1] == 1 {
				return 0, false
			}
		}
	}
	if len(l.Ops) > 2 && !hasMulDiv {
		return 0, false
	}
	res := evaluate(nums, ops, false)
	if !res.ok || !res.allInteger || !res.nonNeg || res.value.n > 999 {
		return 0, false
	}
	return int(res.value.n), true
}

// generateOperasi: sebisa mungkin jawaban tunggal; kalau lama gak ketemu,
// boleh 2 jawaban (dua-duanya diterima pas ngecek).
func generateOperasi(l Level, r *rand.Rand) puzzle {
	var fallback *puzzle
	for attempt := 0; attempt < 400; attempt++ {
		nums := make([]int, l.Count)
		for i := range nums {
			nums[i] = randIn(r, l.Min, l.Max)
		}
		ops := randOps(r, l)
		target, ok := fair(l, nums, ops)
		if !ok {
			continue
		}
		p := puzzle{Target: target, Nums: nums, AnswerNums: nums, AnswerOps: ops}
		p.Solutions = countOpSolutions(nums, l.Ops, target)
		if p.Solutions == 1 {
			return p
		}
		if p.Solutions == 2 && fallback == nil {
			fallback = &p
		}
		if attempt > 250 && fallback != nil {
			break
		}
	}
	if fallback != nil {
		return *fallback
	}
	return safePuzzle(l)
}

// generateAngka: susunan kartu yang bener hampir selalu lebih dari satu
// (a + b = b + a), jadi ambil kandidat yang jawabannya paling sedikit.
func generateAngka(l Level, r *rand.Rand) puzzle {
	var best *puzzle
	for attempt := 0; attempt < 300; attempt++ {
		perm := r.Perm(l.Max - l.Min + 1)[:l.Pool]
		pool := make([]int, l.Pool)
		for i, v := range perm {
			pool[i] = l.Min + v
		}
		nums := append([]int(nil), pool[:l.Count]...) // pool udah acak
		ops := randOps(r, l)
		target, ok := fair(l, nums, ops)
		if !ok {
			continue
		}
		limit := 1 << 30
		if best != nil {
			limit = best.Solutions
		}
		n := countNumSolutions(pool, ops, target, limit)
		if best != nil && n >= best.Solutions {
			continue
		}
		r.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
		best = &puzzle{Target: target, Ops: ops, Pool: pool, AnswerNums: nums, AnswerOps: ops, Solutions: n}
		if n <= 2 || attempt > 60 {
			break
		}
	}
	if best != nil {
		return *best
	}
	return safePuzzle(l)
}

// safePuzzle: praktis gak kejadian, tapi tetap balikin soal yang valid.
func safePuzzle(l Level) puzzle {
	nums := make([]int, l.Count)
	ops := make([]Op, l.Count-1)
	target := 0
	for i := range nums {
		nums[i] = i + 2
		target += nums[i]
	}
	for i := range ops {
		ops[i] = Add
	}
	p := puzzle{Target: target, AnswerNums: nums, AnswerOps: ops, Solutions: 1}
	if l.Pool > 0 {
		p.Ops = ops
		p.Pool = append([]int(nil), nums...)
		for i := len(nums); i < l.Pool; i++ {
			p.Pool = append(p.Pool, 20+i)
		}
	} else {
		p.Nums = nums
	}
	return p
}

// Bintang per soal: benar di percobaan ke-1/2/3 = 3/2/1, gagal = 0.
const MaxTries = 3

func starsFor(tries int) int { return MaxTries + 1 - tries }
