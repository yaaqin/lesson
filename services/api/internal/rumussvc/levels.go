package rumussvc

// Mode game Rumus. Level-nya ditulis di kode (bukan tabel) karena soalnya
// di-generate, bukan diambil dari bank soal.
type Mode string

const (
	ModeOperasi Mode = "operasi" // angka dikunci, tebak operasinya
	ModeAngka   Mode = "angka"   // operasi dikunci, isi slot pakai kartu angka
)

type Level struct {
	Code   string
	Name   string
	Desc   string
	Count  int // jumlah angka di rumus -> slot operasi = Count-1
	Ops    []Op
	Min    int
	Max    int
	Pool   int // mode angka: jumlah kartu (Count + pengecoh), 0 di mode operasi
	Rounds int
}

func (l Level) MaxStars() int { return l.Rounds * MaxTries }

var plusMinus = []Op{Add, Sub}
var plusMinusTimes = []Op{Add, Sub, Mul}
var allOps = []Op{Add, Sub, Mul, Div}

var levels = map[Mode][]Level{
	ModeOperasi: {
		{Code: "pemanasan", Name: "Pemanasan", Desc: "3 angka, cuma + dan −", Count: 3, Ops: plusMinus, Min: 1, Max: 20, Rounds: 8},
		{Code: "kali-masuk", Name: "Kali Masuk", Desc: "3 angka, + − ×. Kali dihitung duluan!", Count: 3, Ops: plusMinusTimes, Min: 1, Max: 12, Rounds: 8},
		{Code: "empat-operasi", Name: "Empat Operasi", Desc: "4 angka, + − × ÷", Count: 4, Ops: allOps, Min: 1, Max: 12, Rounds: 8},
		{Code: "rantai-panjang", Name: "Rantai Panjang", Desc: "5 angka, + − × ÷, angka sampai 25", Count: 5, Ops: allOps, Min: 1, Max: 25, Rounds: 8},
	},
	ModeAngka: {
		{Code: "pemanasan", Name: "Pemanasan", Desc: "3 slot, + dan −, 5 kartu", Count: 3, Ops: plusMinus, Min: 1, Max: 20, Pool: 5, Rounds: 8},
		{Code: "kali-masuk", Name: "Kali Masuk", Desc: "3 slot, + − ×, 5 kartu", Count: 3, Ops: plusMinusTimes, Min: 1, Max: 12, Pool: 5, Rounds: 8},
		{Code: "empat-operasi", Name: "Empat Operasi", Desc: "4 slot, + − × ÷, 6 kartu", Count: 4, Ops: allOps, Min: 1, Max: 12, Pool: 6, Rounds: 8},
		{Code: "rantai-panjang", Name: "Rantai Panjang", Desc: "5 slot, + − × ÷, 7 kartu sampai 25", Count: 5, Ops: allOps, Min: 1, Max: 25, Pool: 7, Rounds: 8},
	},
}

func findLevel(mode Mode, code string) (Level, bool) {
	for _, l := range levels[mode] {
		if l.Code == code {
			return l, true
		}
	}
	return Level{}, false
}
