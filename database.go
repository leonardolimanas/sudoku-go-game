package main

import (
	"database/sql"
	"log"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB

// InitDB initializes the SQLite database and creates tables
func InitDB() error {
	var err error
	db, err = sql.Open("sqlite3", "./sudoku.db")
	if err != nil {
		return err
	}

	// Create games table
	createGamesTable := `
	CREATE TABLE IF NOT EXISTS games (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		game_id TEXT NOT NULL,
		difficulty TEXT NOT NULL,
		start_time INTEGER,
		end_time INTEGER,
		errors INTEGER DEFAULT 0,
		completed BOOLEAN DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`

	_, err = db.Exec(createGamesTable)
	if err != nil {
		return err
	}

	// Create rankings table
	createRankingsTable := `
	CREATE TABLE IF NOT EXISTS rankings (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		player_name TEXT NOT NULL,
		time_seconds INTEGER NOT NULL,
		difficulty TEXT NOT NULL,
		errors INTEGER DEFAULT 0,
		score INTEGER NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`

	_, err = db.Exec(createRankingsTable)
	if err != nil {
		return err
	}

	// Create index for faster queries
	createIndex := `
	CREATE INDEX IF NOT EXISTS idx_rankings_difficulty_score ON rankings(difficulty, score ASC);`

	_, err = db.Exec(createIndex)
	if err != nil {
		return err
	}

	log.Println("Banco de dados inicializado com sucesso")
	return nil
}

// SaveGame saves a game record
func SaveGame(gameID, difficulty string, startTime, endTime int64, errors int, completed bool) error {
	query := `
	INSERT INTO games (game_id, difficulty, start_time, end_time, errors, completed)
	VALUES (?, ?, ?, ?, ?, ?)`

	_, err := db.Exec(query, gameID, difficulty, startTime, endTime, errors, completed)
	return err
}

// Ranking represents a ranking entry
type Ranking struct {
	ID          int       `json:"id"`
	PlayerName  string    `json:"player_name"`
	TimeSeconds int       `json:"time_seconds"`
	Difficulty  string    `json:"difficulty"`
	Errors      int       `json:"errors"`
	Score       int       `json:"score"`
	CreatedAt   time.Time `json:"created_at"`
}

// SaveRanking saves a ranking entry
func SaveRanking(playerName string, timeSeconds int, difficulty string, errors int, score int) error {
	query := `
	INSERT INTO rankings (player_name, time_seconds, difficulty, errors, score)
	VALUES (?, ?, ?, ?, ?)`

	_, err := db.Exec(query, playerName, timeSeconds, difficulty, errors, score)
	return err
}

// GetRankings retrieves rankings with pagination
func GetRankings(difficulty string, limit, offset int) ([]Ranking, error) {
	var rankings []Ranking
	var rows *sql.Rows
	var err error

	if difficulty == "" || difficulty == "all" {
		query := `
		SELECT id, player_name, time_seconds, difficulty, errors, score, created_at
		FROM rankings
		ORDER BY score ASC, time_seconds ASC
		LIMIT ? OFFSET ?`
		rows, err = db.Query(query, limit, offset)
	} else {
		query := `
		SELECT id, player_name, time_seconds, difficulty, errors, score, created_at
		FROM rankings
		WHERE difficulty = ?
		ORDER BY score ASC, time_seconds ASC
		LIMIT ? OFFSET ?`
		rows, err = db.Query(query, difficulty, limit, offset)
	}

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var r Ranking
		var createdAtStr string
		err := rows.Scan(&r.ID, &r.PlayerName, &r.TimeSeconds, &r.Difficulty, &r.Errors, &r.Score, &createdAtStr)
		if err != nil {
			return nil, err
		}
		r.CreatedAt, _ = time.Parse("2006-01-02 15:04:05", createdAtStr)
		rankings = append(rankings, r)
	}

	return rankings, rows.Err()
}

// GetRankingsCount returns the total count of rankings
func GetRankingsCount(difficulty string) (int, error) {
	var count int
	var err error

	if difficulty == "" || difficulty == "all" {
		err = db.QueryRow("SELECT COUNT(*) FROM rankings").Scan(&count)
	} else {
		err = db.QueryRow("SELECT COUNT(*) FROM rankings WHERE difficulty = ?", difficulty).Scan(&count)
	}

	return count, err
}

