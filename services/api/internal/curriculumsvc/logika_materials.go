package curriculumsvc

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
)

// Materi belajar Latihan Logika (migrations/0019). Materinya boleh dibaca
// bebas (gak ada nyawa / kunci di sini); kunci & nyawa tetap dicek pas
// challenge-nya dimulai lewat StartChallenge.

var ErrMaterialNotFound = errors.New("material not found")

type LogikaMaterialItem struct {
	Code          string `json:"code"`
	Title         string `json:"title"`
	Summary       string `json:"summary"`
	ChallengeID   string `json:"challengeId"`
	ChallengeName string `json:"challengeName"`
	BatchID       string `json:"batchId"`
	BatchName     string `json:"batchName"`
}

type LogikaMaterialDetail struct {
	LogikaMaterialItem
	Material json.RawMessage `json:"material"`
	PrevCode string          `json:"prevCode,omitempty"`
	NextCode string          `json:"nextCode,omitempty"`
}

const logikaMaterialSelect = `
	SELECT m.code, m.title, m.summary, c.id, c.name, b.id, b.name
	FROM logika_materials m
	JOIN challenges c ON c.id = m.challenge_id
	JOIN batches b ON b.id = c.batch_id
`

// ListLogikaMaterials: urut batch lalu urutan challenge di batch.
func (s *Service) ListLogikaMaterials(ctx context.Context) ([]LogikaMaterialItem, error) {
	rows, err := s.db.Query(ctx, logikaMaterialSelect+` ORDER BY b.order_index, c.order_index, m.order_index`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []LogikaMaterialItem{}
	for rows.Next() {
		var it LogikaMaterialItem
		if err := rows.Scan(&it.Code, &it.Title, &it.Summary, &it.ChallengeID, &it.ChallengeName, &it.BatchID, &it.BatchName); err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	return items, rows.Err()
}

func (s *Service) GetLogikaMaterial(ctx context.Context, code string) (*LogikaMaterialDetail, error) {
	var d LogikaMaterialDetail
	err := s.db.QueryRow(ctx, `
		SELECT m.code, m.title, m.summary, c.id, c.name, b.id, b.name, m.material
		FROM logika_materials m
		JOIN challenges c ON c.id = m.challenge_id
		JOIN batches b ON b.id = c.batch_id
		WHERE m.code = $1
	`, code).Scan(&d.Code, &d.Title, &d.Summary, &d.ChallengeID, &d.ChallengeName, &d.BatchID, &d.BatchName, &d.Material)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrMaterialNotFound
	}
	if err != nil {
		return nil, err
	}
	// Materi sebelum/sesudah buat navigasi di bawah halaman.
	all, err := s.ListLogikaMaterials(ctx)
	if err != nil {
		return nil, err
	}
	for i, it := range all {
		if it.Code != code {
			continue
		}
		if i > 0 {
			d.PrevCode = all[i-1].Code
		}
		if i < len(all)-1 {
			d.NextCode = all[i+1].Code
		}
	}
	return &d, nil
}
