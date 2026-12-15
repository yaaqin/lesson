package rumussvc

import (
	"math/rand/v2"
	"slices"
	"testing"
)

func TestEvaluateUrutanOperasi(t *testing.T) {
	res := evaluate([]int{5, 5, 2, 100, 78}, []Op{Add, Mul, Add, Sub}, true)
	want := []string{"5 + 5 × 2 + 100 − 78", "5 + 10 + 100 − 78", "15 + 100 − 78", "115 − 78", "37"}
	if !slices.Equal(res.steps, want) || !hits(res, 37) {
		t.Fatalf("steps = %q", res.steps)
	}
	if r := evaluate([]int{7, 2, 2}, []Op{Div, Mul}, false); !hits(r, 7) || r.allInteger {
		t.Fatalf("7 ÷ 2 × 2 = %v (allInteger %v)", r.value, r.allInteger)
	}
	if r := evaluate([]int{3, 0}, []Op{Div}, false); r.ok {
		t.Fatal("bagi 0 harusnya gak valid")
	}
	if got := evaluate([]int{5, 5, 2}, []Op{Mul, Div}, true).steps[2]; got != "25/2" {
		t.Fatalf("pecahan = %q", got)
	}
	if got := evaluate([]int{2, 9, 3}, []Op{Sub, Mul}, true).steps[2]; got != "−25" {
		t.Fatalf("negatif = %q", got)
	}
}

func TestCountSolutions(t *testing.T) {
	if n := countOpSolutions([]int{4, 3, 2}, plusMinusTimes, 10); n != 2 {
		t.Fatalf("4 _ 3 _ 2 = 10 punya 2 jawaban, dapet %d", n)
	}
	// 2 + 3 = 5 dan 3 + 2 = 5
	if n := countNumSolutions([]int{2, 3, 9}, []Op{Add}, 5, 100); n != 2 {
		t.Fatalf("kartu jumlah 5 = %d", n)
	}
	if !usesPool([]int{3, 3}, []int{3, 1, 3}) || usesPool([]int{3, 3}, []int{3, 1}) {
		t.Fatal("usesPool salah ngitung kartu dobel")
	}
}

func TestGenerator(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for mode, ls := range levels {
		for _, l := range ls {
			worst := 0
			for i := 0; i < 100; i++ {
				var p puzzle
				if mode == ModeOperasi {
					p = generateOperasi(l, r)
				} else {
					p = generateAngka(l, r)
				}
				res := evaluate(p.AnswerNums, p.AnswerOps, false)
				if !hits(res, p.Target) || !res.allInteger || !res.nonNeg {
					t.Fatalf("%s/%s: jawaban generator gak pas: %+v", mode, l.Code, p)
				}
				if p.Solutions < 1 {
					t.Fatalf("%s/%s: solutions %d", mode, l.Code, p.Solutions)
				}
				if mode == ModeOperasi {
					if len(p.Nums) != l.Count || p.Solutions > 2 {
						t.Fatalf("%s/%s: %+v", mode, l.Code, p)
					}
				} else {
					if len(p.Pool) != l.Pool || len(p.Ops) != l.Count-1 || !usesPool(p.AnswerNums, p.Pool) {
						t.Fatalf("%s/%s: %+v", mode, l.Code, p)
					}
				}
				worst = max(worst, p.Solutions)
			}
			t.Logf("%s/%s: jawaban terbanyak per soal %d", mode, l.Code, worst)
		}
	}
}
