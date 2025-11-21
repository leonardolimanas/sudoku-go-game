package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins for development
	},
}

// GameState represents the current state of the game
type GameState struct {
	Puzzle     Board  `json:"puzzle"`
	Solved     Board  `json:"solved"`
	Player     Board  `json:"player"`
	Difficulty string `json:"difficulty"`
}

// Move represents a player's move
type Move struct {
	Row int `json:"row"`
	Col int `json:"col"`
	Num int `json:"num"`
}

// Response represents API responses
type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

var games = make(map[string]*GameState)

func main() {
	// Initialize database
	if err := InitDB(); err != nil {
		log.Fatal("Erro ao inicializar banco de dados:", err)
	}

	r := mux.NewRouter()

	// API routes
	api := r.PathPrefix("/api").Subrouter()
	api.HandleFunc("/new-game", newGameHandler).Methods("POST")
	api.HandleFunc("/move", moveHandler).Methods("POST")
	api.HandleFunc("/validate", validateHandler).Methods("POST")
	api.HandleFunc("/solve", solveHandler).Methods("POST")
	api.HandleFunc("/save-score", saveScoreHandler).Methods("POST")
	api.HandleFunc("/rankings", rankingsHandler).Methods("GET")

	// WebSocket endpoint for real-time updates
	r.HandleFunc("/ws", handleWebSocket)

	// Serve static files
	r.PathPrefix("/").Handler(http.StripPrefix("/", http.FileServer(http.Dir("./static/"))))

	// Start server
	port := ":8080"
	log.Printf("Servidor iniciado em http://localhost%s", port)
	log.Fatal(http.ListenAndServe(port, r))
}

func newGameHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	var req struct {
		Difficulty string `json:"difficulty"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		json.NewEncoder(w).Encode(Response{
			Success: false,
			Message: "Erro ao processar requisição",
		})
		return
	}

	if req.Difficulty == "" {
		req.Difficulty = Medium
	}

	puzzle, solved := Generate(req.Difficulty)
	gameID := strconv.FormatInt(time.Now().UnixNano(), 10)

	game := &GameState{
		Puzzle:     puzzle,
		Solved:     solved,
		Player:     puzzle,
		Difficulty: req.Difficulty,
	}

	games[gameID] = game

	json.NewEncoder(w).Encode(Response{
		Success: true,
		Data: map[string]interface{}{
			"gameId":     gameID,
			"puzzle":     game.Puzzle,
			"solved":     game.Solved,
			"player":     game.Player,
			"difficulty": game.Difficulty,
		},
	})
}

func moveHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	var req struct {
		GameID string `json:"gameId"`
		Move   Move   `json:"move"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		json.NewEncoder(w).Encode(Response{
			Success: false,
			Message: "Erro ao processar requisição",
		})
		return
	}

	game, exists := games[req.GameID]
	if !exists {
		json.NewEncoder(w).Encode(Response{
			Success: false,
			Message: "Jogo não encontrado",
		})
		return
	}

	// Check if cell is part of the original puzzle
	if game.Puzzle[req.Move.Row][req.Move.Col] != 0 {
		json.NewEncoder(w).Encode(Response{
			Success: false,
			Message: "Esta célula faz parte do puzzle original",
		})
		return
	}

	// Validate move against current player board
	if !isValidMoveInBoard(&game.Player, req.Move.Row, req.Move.Col, req.Move.Num) {
		json.NewEncoder(w).Encode(Response{
			Success: false,
			Message: "Movimento inválido",
		})
		return
	}

	// Apply move
	game.Player[req.Move.Row][req.Move.Col] = req.Move.Num

	// Check if game is complete
	isComplete := IsComplete(game.Player)

	json.NewEncoder(w).Encode(Response{
		Success: true,
		Data: map[string]interface{}{
			"player":   game.Player,
			"complete": isComplete,
		},
	})
}

func validateHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	var req struct {
		GameID string `json:"gameId"`
		Move   Move   `json:"move"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		json.NewEncoder(w).Encode(Response{
			Success: false,
			Message: "Erro ao processar requisição",
		})
		return
	}

	game, exists := games[req.GameID]
	if !exists {
		json.NewEncoder(w).Encode(Response{
			Success: false,
			Message: "Jogo não encontrado",
		})
		return
	}

	isValid := isValidMoveInBoard(&game.Player, req.Move.Row, req.Move.Col, req.Move.Num)

	json.NewEncoder(w).Encode(Response{
		Success: true,
		Data: map[string]interface{}{
			"valid": isValid,
		},
	})
}

func solveHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	var req struct {
		GameID string `json:"gameId"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		json.NewEncoder(w).Encode(Response{
			Success: false,
			Message: "Erro ao processar requisição",
		})
		return
	}

	game, exists := games[req.GameID]
	if !exists {
		json.NewEncoder(w).Encode(Response{
			Success: false,
			Message: "Jogo não encontrado",
		})
		return
	}

	json.NewEncoder(w).Encode(Response{
		Success: true,
		Data: map[string]interface{}{
			"solved": game.Solved,
		},
	})
}

// isValidMoveInBoard checks if placing a number at a position is valid in the current board
func isValidMoveInBoard(board *Board, row, col, num int) bool {
	// Check row
	for c := 0; c < 9; c++ {
		if c != col && board[row][c] == num {
			return false
		}
	}

	// Check column
	for r := 0; r < 9; r++ {
		if r != row && board[r][col] == num {
			return false
		}
	}

	// Check 3x3 box
	boxRow := (row / 3) * 3
	boxCol := (col / 3) * 3
	for r := boxRow; r < boxRow+3; r++ {
		for c := boxCol; c < boxCol+3; c++ {
			if (r != row || c != col) && board[r][c] == num {
				return false
			}
		}
	}

	return true
}

func saveScoreHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	var req struct {
		PlayerName  string `json:"player_name"`
		TimeSeconds int    `json:"time_seconds"`
		Difficulty  string `json:"difficulty"`
		Errors      int    `json:"errors"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		json.NewEncoder(w).Encode(Response{
			Success: false,
			Message: "Erro ao processar requisição",
		})
		return
	}

	// Calculate score: (time_seconds * difficulty_multiplier) - (errors * penalty)
	var multiplier float64
	switch req.Difficulty {
	case Easy:
		multiplier = 1.0
	case Medium:
		multiplier = 1.5
	case Hard:
		multiplier = 2.0
	default:
		multiplier = 1.0
	}

	penalty := 50
	score := int(float64(req.TimeSeconds)*multiplier) - (req.Errors * penalty)

	if err := SaveRanking(req.PlayerName, req.TimeSeconds, req.Difficulty, req.Errors, score); err != nil {
		json.NewEncoder(w).Encode(Response{
			Success: false,
			Message: "Erro ao salvar pontuação: " + err.Error(),
		})
		return
	}

	json.NewEncoder(w).Encode(Response{
		Success: true,
		Message: "Pontuação salva com sucesso",
	})
}

func rankingsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	difficulty := r.URL.Query().Get("difficulty")
	if difficulty == "" {
		difficulty = "all"
	}

	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")

	limit := 10
	offset := 0

	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	if offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			offset = o
		}
	}

	rankings, err := GetRankings(difficulty, limit, offset)
	if err != nil {
		json.NewEncoder(w).Encode(Response{
			Success: false,
			Message: "Erro ao buscar rankings: " + err.Error(),
		})
		return
	}

	total, err := GetRankingsCount(difficulty)
	if err != nil {
		json.NewEncoder(w).Encode(Response{
			Success: false,
			Message: "Erro ao contar rankings: " + err.Error(),
		})
		return
	}

	json.NewEncoder(w).Encode(Response{
		Success: true,
		Data: map[string]interface{}{
			"rankings": rankings,
			"total":    total,
			"limit":    limit,
			"offset":   offset,
		},
	})
}

func handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Print("Erro ao fazer upgrade para WebSocket:", err)
		return
	}
	defer conn.Close()

	// Simple echo server for now
	for {
		messageType, message, err := conn.ReadMessage()
		if err != nil {
			log.Println("Erro ao ler mensagem:", err)
			break
		}

		log.Printf("Recebido: %s", message)

		if err := conn.WriteMessage(messageType, message); err != nil {
			log.Println("Erro ao escrever mensagem:", err)
			break
		}
	}
}
