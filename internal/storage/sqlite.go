package storage

import (
	"database/sql"
	"encoding/json"
	"errors"
	"financial-up-analyzer/internal/model"

	_ "github.com/mattn/go-sqlite3"
)

type SQLiteRepository struct {
	db *sql.DB
}

func NewSQLiteRepository(dbPath string) (*SQLiteRepository, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	repo := &SQLiteRepository{db: db}
	if err := repo.initTables(); err != nil {
		return nil, err
	}

	return repo, nil
}

func (r *SQLiteRepository) initTables() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS contents (
			id TEXT PRIMARY KEY,
			source_type TEXT NOT NULL,
			up主_id TEXT,
			platform TEXT,
			raw_text TEXT,
			timestamp DATETIME,
			metadata TEXT
		)`,
		`CREATE TABLE IF NOT EXISTS predictions (
			id TEXT PRIMARY KEY,
			up主_id TEXT,
			content_id TEXT,
			domain TEXT,
			prediction_text TEXT,
			target TEXT,
			direction TEXT,
			time_horizon TEXT,
			confidence REAL,
			created_at DATETIME,
			verified INTEGER,
			actual_result TEXT
		)`,
		`CREATE TABLE IF NOT EXISTS up主s (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			platform TEXT,
			followers INTEGER,
			created_at DATETIME,
			updated_at DATETIME,
			tags TEXT
		)`,
		`CREATE INDEX IF NOT EXISTS idx_predictions_up主_id ON predictions(up主_id)`,
		`CREATE INDEX IF NOT EXISTS idx_predictions_domain ON predictions(domain)`,
		`CREATE INDEX IF NOT EXISTS idx_contents_up主_id ON contents(up主_id)`,
	}

	for _, query := range queries {
		if _, err := r.db.Exec(query); err != nil {
			return err
		}
	}

	return nil
}

func (r *SQLiteRepository) SaveContent(content *model.Content) error {
	if content == nil {
		return errors.New("content is nil")
	}

	metadataJSON, err := json.Marshal(content.Metadata)
	if err != nil {
		metadataJSON = []byte("{}")
	}

	query := `INSERT OR REPLACE INTO contents (id, source_type, up主_id, platform, raw_text, timestamp, metadata)
              VALUES (?, ?, ?, ?, ?, ?, ?)`

	_, err = r.db.Exec(query,
		content.ID,
		content.SourceType,
		content.Up主ID,
		content.Platform,
		content.RawText,
		content.Timestamp,
		metadataJSON,
	)

	return err
}

func (r *SQLiteRepository) SavePrediction(prediction *model.Prediction) error {
	if prediction == nil {
		return errors.New("prediction is nil")
	}

	query := `INSERT OR REPLACE INTO predictions 
              (id, up主_id, content_id, domain, prediction_text, target, direction, time_horizon, confidence, created_at, verified, actual_result)
              VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	_, err := r.db.Exec(query,
		prediction.ID,
		prediction.Up主ID,
		prediction.ContentID,
		prediction.Domain,
		prediction.PredictionText,
		prediction.Target,
		prediction.Direction,
		prediction.TimeHorizon,
		prediction.Confidence,
		prediction.CreatedAt,
		prediction.Verified,
		prediction.ActualResult,
	)

	return err
}

func (r *SQLiteRepository) GetUp主ByID(id string) (*model.Up主, error) {
	query := `SELECT id, name, platform, followers, created_at, updated_at, tags FROM up主s WHERE id = ?`

	row := r.db.QueryRow(query, id)

	var up主 model.Up主
	var tagsJSON string

	err := row.Scan(&up主.ID, &up主.Name, &up主.Platform, &up主.Followers, &up主.CreatedAt, &up主.UpdatedAt, &tagsJSON)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	if tagsJSON != "" {
		json.Unmarshal([]byte(tagsJSON), &up主.Tags)
	}

	return &up主, nil
}

func (r *SQLiteRepository) GetPredictionsByUp主(up主ID string) ([]*model.Prediction, error) {
	query := `SELECT id, up主_id, content_id, domain, prediction_text, target, direction, time_horizon, confidence, created_at, verified, actual_result 
              FROM predictions WHERE up主_id = ? ORDER BY created_at DESC`

	rows, err := r.db.Query(query, up主ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var predictions []*model.Prediction
	for rows.Next() {
		var pred model.Prediction
		err := rows.Scan(
			&pred.ID,
			&pred.Up主ID,
			&pred.ContentID,
			&pred.Domain,
			&pred.PredictionText,
			&pred.Target,
			&pred.Direction,
			&pred.TimeHorizon,
			&pred.Confidence,
			&pred.CreatedAt,
			&pred.Verified,
			&pred.ActualResult,
		)
		if err != nil {
			return nil, err
		}
		predictions = append(predictions, &pred)
	}

	return predictions, nil
}

func (r *SQLiteRepository) GetPredictionsByDomain(domain model.Domain) ([]*model.Prediction, error) {
	query := `SELECT id, up主_id, content_id, domain, prediction_text, target, direction, time_horizon, confidence, created_at, verified, actual_result 
              FROM predictions WHERE domain = ? ORDER BY created_at DESC`

	rows, err := r.db.Query(query, domain)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var predictions []*model.Prediction
	for rows.Next() {
		var pred model.Prediction
		err := rows.Scan(
			&pred.ID,
			&pred.Up主ID,
			&pred.ContentID,
			&pred.Domain,
			&pred.PredictionText,
			&pred.Target,
			&pred.Direction,
			&pred.TimeHorizon,
			&pred.Confidence,
			&pred.CreatedAt,
			&pred.Verified,
			&pred.ActualResult,
		)
		if err != nil {
			return nil, err
		}
		predictions = append(predictions, &pred)
	}

	return predictions, nil
}

func (r *SQLiteRepository) Close() error {
	return r.db.Close()
}
