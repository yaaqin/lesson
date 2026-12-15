package rumussvc

import (
	"context"
	"encoding/json"
	"errors"
	"math/rand/v2"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Game Logika "Rumus" (migrations/0018). Server yang pegang kendali: soal
// di-generate & disimpen di rumus_sessions.puzzles (kunci jawaban gak pernah
// dikirim sebelum soalnya selesai), tiap percobaan dicek di sini, bintang
// dihitung di sini. Gak pakai nyawa, boleh diulang sepuasnya.

var (
	ErrNotFound      = errors.New("not found")
	ErrInvalidAnswer = errors.New("invalid answer")
	ErrWrongRound    = errors.New("wrong round")
	ErrFinished      = errors.New("session finished")
)

type Service struct {
	db *pgxpool.Pool
}

func NewService(db *pgxpool.Pool) *Service {
	return &Service{db: db}
}

// --- Kontrak API ---

type LevelInfo struct {
	Code      string `json:"code"`
	Name      string `json:"name"`
	Desc      string `json:"desc"`
	Count     int    `json:"count"`
	Ops       []Op   `json:"ops"`
	Pool      int    `json:"pool,omitempty"`
	Rounds    int    `json:"rounds"`
	MaxStars  int    `json:"maxStars"`
	BestStars int    `json:"bestStars"`
	Played    int    `json:"played"` // sesi yang udah selesai
}

type ModeInfo struct {
	Mode   Mode        `json:"mode"`
	Levels []LevelInfo `json:"levels"`
}

// PublicPuzzle: bentuk soal yang dikirim ke pemain -- tanpa kunci jawaban.
type PublicPuzzle struct {
	Target int   `json:"target"`
	Nums   []int `json:"nums,omitempty"`
	Ops    []Op  `json:"ops,omitempty"`
	Pool   []int `json:"pool,omitempty"`
}

type StartResult struct {
	SessionID string         `json:"sessionId"`
	Mode      Mode           `json:"mode"`
	Level     LevelInfo      `json:"level"`
	MaxTries  int            `json:"maxTries"`
	Puzzles   []PublicPuzzle `json:"puzzles"`
}

type Answer struct {
	Round int   `json:"round"`
	Ops   []Op  `json:"ops,omitempty"`  // mode operasi
	Nums  []int `json:"nums,omitempty"` // mode angka
}

type Reveal struct {
	Nums  []int    `json:"nums"`
	Ops   []Op     `json:"ops"`
	Steps []string `json:"steps"`
}

type CheckResult struct {
	Correct    bool     `json:"correct"`
	Value      *string  `json:"value"` // nil = ada pembagian dengan 0
	Steps      []string `json:"steps"`
	TriesLeft  int      `json:"triesLeft"`
	RoundDone  bool     `json:"roundDone"`
	Stars      int      `json:"stars"`
	Answer     *Reveal  `json:"answer,omitempty"` // dikirim pas kesempatan habis
	Finished   bool     `json:"finished"`
	TotalStars int      `json:"totalStars"`
	MaxStars   int      `json:"maxStars"`
	BestStars  int      `json:"bestStars"`
}

func levelInfo(l Level) LevelInfo {
	return LevelInfo{
		Code: l.Code, Name: l.Name, Desc: l.Desc, Count: l.Count, Ops: l.Ops,
		Pool: l.Pool, Rounds: l.Rounds, MaxStars: l.MaxStars(),
	}
}

// --- Daftar level + rekor ---

func (s *Service) ListModes(ctx context.Context, userID string) ([]ModeInfo, error) {
	type key struct{ mode, level string }
	best := map[key][2]int{}
	rows, err := s.db.Query(ctx, `
		SELECT mode, level_code, MAX(stars_total), COUNT(*)
		FROM rumus_sessions
		WHERE user_id = $1 AND completed_at IS NOT NULL
		GROUP BY mode, level_code
	`, userID)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var k key
		var b, n int
		if err := rows.Scan(&k.mode, &k.level, &b, &n); err != nil {
			rows.Close()
			return nil, err
		}
		best[k] = [2]int{b, n}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	out := []ModeInfo{}
	for _, mode := range []Mode{ModeOperasi, ModeAngka} {
		m := ModeInfo{Mode: mode, Levels: []LevelInfo{}}
		for _, l := range levels[mode] {
			info := levelInfo(l)
			bn := best[key{string(mode), l.Code}]
			info.BestStars, info.Played = bn[0], bn[1]
			m.Levels = append(m.Levels, info)
		}
		out = append(out, m)
	}
	return out, nil
}

// --- Mulai sesi ---

func (s *Service) Start(ctx context.Context, userID string, mode Mode, levelCode string) (*StartResult, error) {
	l, ok := findLevel(mode, levelCode)
	if !ok {
		return nil, ErrNotFound
	}
	r := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	puzzles := make([]puzzle, l.Rounds)
	public := make([]PublicPuzzle, l.Rounds)
	for i := range puzzles {
		if mode == ModeOperasi {
			puzzles[i] = generateOperasi(l, r)
		} else {
			puzzles[i] = generateAngka(l, r)
		}
		p := puzzles[i]
		public[i] = PublicPuzzle{Target: p.Target, Nums: p.Nums, Ops: p.Ops, Pool: p.Pool}
	}
	raw, err := json.Marshal(puzzles)
	if err != nil {
		return nil, err
	}
	var id string
	if err := s.db.QueryRow(ctx, `
		INSERT INTO rumus_sessions (user_id, mode, level_code, puzzles, max_stars)
		VALUES ($1, $2, $3, $4, $5) RETURNING id
	`, userID, string(mode), l.Code, raw, l.MaxStars()).Scan(&id); err != nil {
		return nil, err
	}
	return &StartResult{SessionID: id, Mode: mode, Level: levelInfo(l), MaxTries: MaxTries, Puzzles: public}, nil
}

// --- Cek satu percobaan ---

func (s *Service) Check(ctx context.Context, userID, sessionID string, ans Answer) (*CheckResult, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var mode, levelCode string
	var raw []byte
	var completed bool
	err = tx.QueryRow(ctx, `
		SELECT mode, level_code, puzzles, completed_at IS NOT NULL
		FROM rumus_sessions WHERE id = $1 AND user_id = $2 FOR UPDATE
	`, sessionID, userID).Scan(&mode, &levelCode, &raw, &completed)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if completed {
		return nil, ErrFinished
	}
	l, ok := findLevel(Mode(mode), levelCode)
	if !ok {
		return nil, ErrNotFound
	}
	var puzzles []puzzle
	if err := json.Unmarshal(raw, &puzzles); err != nil {
		return nil, err
	}

	// Soal harus dikerjain urut: cuma soal pertama yang belum selesai yang bisa dicek.
	cur := slices.IndexFunc(puzzles, func(p puzzle) bool { return !p.Done })
	if cur < 0 {
		return nil, ErrFinished
	}
	if ans.Round != cur {
		return nil, ErrWrongRound
	}
	p := &puzzles[cur]

	var nums []int
	var ops []Op
	if Mode(mode) == ModeOperasi {
		if len(ans.Ops) != l.Count-1 {
			return nil, ErrInvalidAnswer
		}
		for _, o := range ans.Ops {
			if !o.valid() || !slices.Contains(l.Ops, o) {
				return nil, ErrInvalidAnswer
			}
		}
		nums, ops = p.Nums, ans.Ops
	} else {
		if len(ans.Nums) != l.Count || !usesPool(ans.Nums, p.Pool) {
			return nil, ErrInvalidAnswer
		}
		nums, ops = ans.Nums, p.Ops
	}

	res := evaluate(nums, ops, true)
	p.Tries++
	out := &CheckResult{Steps: res.steps, MaxStars: l.MaxStars()}
	if res.ok {
		v := res.value.String()
		out.Value = &v
	}
	if hits(res, p.Target) {
		p.Done, p.Stars = true, starsFor(p.Tries)
		out.Correct = true
	} else if p.Tries >= MaxTries {
		p.Done = true
		out.Answer = &Reveal{Nums: p.AnswerNums, Ops: p.AnswerOps, Steps: evaluate(p.AnswerNums, p.AnswerOps, true).steps}
	}
	out.RoundDone, out.Stars, out.TriesLeft = p.Done, p.Stars, MaxTries-p.Tries

	total := 0
	finished := true
	for _, q := range puzzles {
		total += q.Stars
		finished = finished && q.Done
	}
	out.TotalStars, out.Finished = total, finished

	raw, err = json.Marshal(puzzles)
	if err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE rumus_sessions
		SET puzzles = $2, stars_total = $3,
		    completed_at = CASE WHEN $4 THEN now() ELSE NULL END
		WHERE id = $1
	`, sessionID, raw, total, finished); err != nil {
		return nil, err
	}
	if finished {
		if err := tx.QueryRow(ctx, `
			SELECT COALESCE(MAX(stars_total), 0) FROM rumus_sessions
			WHERE user_id = $1 AND mode = $2 AND level_code = $3 AND completed_at IS NOT NULL
		`, userID, mode, levelCode).Scan(&out.BestStars); err != nil {
			return nil, err
		}
	}
	return out, tx.Commit(ctx)
}
