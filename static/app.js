class SudokuGame {
    constructor() {
        this.gameId = null;
        this.puzzle = null;
        this.solved = null;
        this.playerBoard = null;
        this.selectedCell = null;
        this.errors = 0;
        this.startTime = null;
        this.timerInterval = null;
        this.currentDifficulty = 'medium';
        this.isPaused = false;
        this.pausedTime = 0;
        this.elapsedBeforePause = 0;
        this.hasStarted = false;
        this.rankingPage = 1;
        this.rankingDifficulty = 'all';
        
        this.initializeEventListeners();
    }

    initializeEventListeners() {
        // Difficulty buttons
        document.querySelectorAll('.difficulty-btn').forEach(btn => {
            btn.addEventListener('click', (e) => {
                document.querySelectorAll('.difficulty-btn').forEach(b => b.classList.remove('active'));
                e.target.classList.add('active');
                this.currentDifficulty = e.target.dataset.difficulty;
            });
        });

        // Action buttons
        document.getElementById('newGameBtn').addEventListener('click', () => this.newGame());
        document.getElementById('pauseBtn').addEventListener('click', () => this.togglePause());
        document.getElementById('solveBtn').addEventListener('click', () => this.solve());
        document.getElementById('clearBtn').addEventListener('click', () => this.clear());
        document.getElementById('rankingBtn').addEventListener('click', () => this.showRanking());
        document.getElementById('resumeBtn').addEventListener('click', () => this.togglePause());
        document.getElementById('playAgainBtn').addEventListener('click', () => {
            document.getElementById('victoryModal').classList.remove('show');
            this.newGame();
        });
        document.getElementById('saveScoreBtn').addEventListener('click', () => this.saveScore());
        document.getElementById('skipScoreBtn').addEventListener('click', () => this.skipScore());
        document.getElementById('closeRankingBtn').addEventListener('click', () => {
            document.getElementById('rankingModal').classList.remove('show');
        });

        // Ranking filters
        document.querySelectorAll('.filter-btn').forEach(btn => {
            btn.addEventListener('click', (e) => {
                document.querySelectorAll('.filter-btn').forEach(b => b.classList.remove('active'));
                e.target.classList.add('active');
                this.rankingDifficulty = e.target.dataset.difficulty;
                this.rankingPage = 1;
                this.loadRankings();
            });
        });

        // Ranking pagination
        document.getElementById('prevPageBtn').addEventListener('click', () => {
            if (this.rankingPage > 1) {
                this.rankingPage--;
                this.loadRankings();
            }
        });
        document.getElementById('nextPageBtn').addEventListener('click', () => {
            this.rankingPage++;
            this.loadRankings();
        });

        // Number selector
        document.querySelectorAll('.number-btn').forEach(btn => {
            btn.addEventListener('click', (e) => {
                const number = parseInt(e.target.closest('.number-btn').dataset.number);
                if (this.selectedCell) {
                    this.makeMove(this.selectedCell.row, this.selectedCell.col, number);
                }
            });
        });

        // Keyboard support
        document.addEventListener('keydown', (e) => {
            if (this.isPaused) return; // Block keyboard input when paused
            
            if (e.key >= '1' && e.key <= '9' && this.selectedCell) {
                this.makeMove(this.selectedCell.row, this.selectedCell.col, parseInt(e.key));
            } else if (e.key === 'Delete' || e.key === 'Backspace') {
                if (this.selectedCell) {
                    this.makeMove(this.selectedCell.row, this.selectedCell.col, 0);
                }
            } else if (e.key.startsWith('Arrow')) {
                this.handleArrowKeys(e.key);
            }
        });
    }

    async newGame() {
        try {
            this.showMessage('Gerando novo jogo...', 'info');
            
            const response = await fetch('/api/new-game', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify({
                    difficulty: this.currentDifficulty
                })
            });

            const data = await response.json();
            
            if (data.success) {
                this.gameId = data.data.gameId;
                this.puzzle = data.data.puzzle;
                this.solved = data.data.solved;
                this.playerBoard = data.data.player;
                
                this.errors = 0;
                this.isPaused = false;
                this.hasStarted = false;
                this.elapsedBeforePause = 0;
                this.pausedTime = 0;
                this.stopTimer();
                document.getElementById('timer').textContent = '00:00';
                document.getElementById('pauseBtn').textContent = 'Pausar';
                document.getElementById('pauseModal').classList.remove('show');
                this.renderBoard();
                this.updateStats();
                this.showMessage('Novo jogo iniciado!', 'success');
            } else {
                this.showMessage('Erro ao criar jogo: ' + data.message, 'error');
            }
        } catch (error) {
            this.showMessage('Erro de conexão: ' + error.message, 'error');
        }
    }

    async makeMove(row, col, num) {
        if (!this.gameId || !this.puzzle) return;
        if (this.isPaused) return; // Block moves when paused
        
        // Start timer on first move
        if (!this.hasStarted) {
            this.hasStarted = true;
            this.startTimer();
        }
        
        // Check if cell is fixed (part of original puzzle)
        if (this.puzzle[row][col] !== 0) {
            this.showMessage('Esta célula faz parte do puzzle original!', 'error');
            return;
        }

        try {
            const response = await fetch('/api/move', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify({
                    gameId: this.gameId,
                    move: {
                        row: row,
                        col: col,
                        num: num
                    }
                })
            });

            const data = await response.json();
            
            if (data.success) {
                this.playerBoard = data.data.player;
                this.renderBoard();
                this.updateStats();
                
                if (data.data.complete) {
                    this.victory();
                } else if (num === 0) {
                    this.showMessage('Célula limpa', 'info');
                } else {
                    // Check if move was correct
                    const cell = document.querySelector(`[data-row="${row}"][data-col="${col}"]`);
                    if (this.playerBoard[row][col] === this.solved[row][col]) {
                        cell.classList.add('correct');
                        setTimeout(() => cell.classList.remove('correct'), 1000);
                    }
                }
            } else {
                this.errors++;
                this.updateStats();
                const cell = document.querySelector(`[data-row="${row}"][data-col="${col}"]`);
                cell.classList.add('error');
                setTimeout(() => cell.classList.remove('error'), 500);
                this.showMessage(data.message || 'Movimento inválido!', 'error');
            }
        } catch (error) {
            this.showMessage('Erro de conexão: ' + error.message, 'error');
        }
    }

    async solve() {
        if (!this.gameId) return;
        
        try {
            const response = await fetch('/api/solve', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify({
                    gameId: this.gameId
                })
            });

            const data = await response.json();
            
            if (data.success && data.data.solved) {
                this.playerBoard = data.data.solved;
                this.renderBoard();
                this.stopTimer();
                this.showMessage('Puzzle resolvido!', 'success');
            }
        } catch (error) {
            this.showMessage('Erro de conexão: ' + error.message, 'error');
        }
    }

    clear() {
        if (!this.gameId || !this.puzzle) return;
        
        this.playerBoard = this.puzzle.map(row => [...row]);
        this.errors = 0;
        this.renderBoard();
        this.updateStats();
        this.showMessage('Tabuleiro limpo!', 'info');
    }

    renderBoard() {
        const board = document.getElementById('sudokuBoard');
        board.innerHTML = '';

        if (!this.playerBoard || !this.puzzle) return;

        for (let row = 0; row < 9; row++) {
            for (let col = 0; col < 9; col++) {
                const cell = document.createElement('div');
                cell.className = 'cell';
                cell.dataset.row = row;
                cell.dataset.col = col;
                
                const value = this.playerBoard[row][col];
                const isFixed = this.puzzle[row][col] !== 0;
                
                if (value !== 0) {
                    cell.textContent = value;
                }
                
                if (isFixed) {
                    cell.classList.add('fixed');
                }
                
                cell.addEventListener('click', () => {
                    if (!isFixed && !this.isPaused) {
                        this.selectCell(row, col);
                    }
                });
                
                board.appendChild(cell);
            }
        }
    }

    selectCell(row, col) {
        // Remove previous selection
        document.querySelectorAll('.cell').forEach(cell => {
            cell.classList.remove('selected');
        });
        
        // Add selection to new cell
        const cell = document.querySelector(`[data-row="${row}"][data-col="${col}"]`);
        if (cell) {
            cell.classList.add('selected');
            this.selectedCell = { row, col };
        }
    }

    handleArrowKeys(key) {
        if (!this.selectedCell) {
            // Select first empty cell
            for (let row = 0; row < 9; row++) {
                for (let col = 0; col < 9; col++) {
                    if (this.puzzle[row][col] === 0) {
                        this.selectCell(row, col);
                        return;
                    }
                }
            }
            return;
        }

        let newRow = this.selectedCell.row;
        let newCol = this.selectedCell.col;

        switch (key) {
            case 'ArrowUp':
                newRow = Math.max(0, newRow - 1);
                break;
            case 'ArrowDown':
                newRow = Math.min(8, newRow + 1);
                break;
            case 'ArrowLeft':
                newCol = Math.max(0, newCol - 1);
                break;
            case 'ArrowRight':
                newCol = Math.min(8, newCol + 1);
                break;
        }

        this.selectCell(newRow, newCol);
    }

    startTimer() {
        this.stopTimer();
        
        // If resuming from pause, adjust start time
        if (this.elapsedBeforePause > 0) {
            this.startTime = Date.now() - this.elapsedBeforePause;
        } else {
            this.startTime = Date.now();
        }
        
        this.timerInterval = setInterval(() => {
            const elapsed = Date.now() - this.startTime;
            const minutes = Math.floor(elapsed / 60000);
            const seconds = Math.floor((elapsed % 60000) / 1000);
            document.getElementById('timer').textContent = 
                `${minutes.toString().padStart(2, '0')}:${seconds.toString().padStart(2, '0')}`;
        }, 1000);
    }

    stopTimer() {
        if (this.timerInterval) {
            clearInterval(this.timerInterval);
            this.timerInterval = null;
        }
    }

    togglePause() {
        if (!this.gameId || !this.hasStarted) return;
        
        if (this.isPaused) {
            // Resume game
            this.isPaused = false;
            document.getElementById('pauseBtn').textContent = 'Pausar';
            document.getElementById('pauseModal').classList.remove('show');
            document.getElementById('sudokuBoard').classList.remove('paused');
            this.startTimer();
        } else {
            // Pause game
            this.isPaused = true;
            document.getElementById('pauseBtn').textContent = 'Retomar';
            
            // Save elapsed time
            if (this.startTime) {
                this.elapsedBeforePause = Date.now() - this.startTime;
            }
            
            this.stopTimer();
            document.getElementById('pauseModal').classList.add('show');
            document.getElementById('sudokuBoard').classList.add('paused');
        }
    }

    getElapsedTime() {
        if (!this.startTime) return '00:00';
        let elapsed;
        if (this.isPaused && this.elapsedBeforePause > 0) {
            elapsed = this.elapsedBeforePause;
        } else if (this.startTime) {
            elapsed = Date.now() - this.startTime;
        } else {
            return '00:00';
        }
        const minutes = Math.floor(elapsed / 60000);
        const seconds = Math.floor((elapsed % 60000) / 1000);
        return `${minutes.toString().padStart(2, '0')}:${seconds.toString().padStart(2, '0')}`;
    }

    getElapsedSeconds() {
        if (!this.startTime) return 0;
        if (this.isPaused && this.elapsedBeforePause > 0) {
            return Math.floor(this.elapsedBeforePause / 1000);
        } else if (this.startTime) {
            return Math.floor((Date.now() - this.startTime) / 1000);
        }
        return 0;
    }

    updateStats() {
        document.getElementById('errors').textContent = this.errors;
        
        if (this.playerBoard && this.puzzle) {
            let filled = 0;
            for (let row = 0; row < 9; row++) {
                for (let col = 0; col < 9; col++) {
                    if (this.playerBoard[row][col] !== 0) {
                        filled++;
                    }
                }
            }
            document.getElementById('filled').textContent = `${filled}/81`;
        }
    }

    victory() {
        this.stopTimer();
        const elapsedTime = this.getElapsedTime();
        const elapsedSeconds = this.getElapsedSeconds();
        
        // Show score modal first
        document.getElementById('scoreTime').textContent = elapsedTime;
        document.getElementById('scoreErrors').textContent = this.errors;
        document.getElementById('scoreDifficulty').textContent = 
            this.currentDifficulty === 'easy' ? 'Fácil' : 
            this.currentDifficulty === 'medium' ? 'Médio' : 'Difícil';
        document.getElementById('scoreModal').classList.add('show');
        
        // Store victory data for later use
        this.victoryTime = elapsedTime;
        this.victoryTimeSeconds = elapsedSeconds;
        this.victoryErrors = this.errors;
        
        this.showMessage('Parabéns! Você completou o Sudoku!', 'success');
    }

    async saveScore() {
        const playerName = document.getElementById('playerNameInput').value.trim();
        if (!playerName) {
            this.showMessage('Por favor, digite seu nome!', 'error');
            return;
        }

        try {
            const response = await fetch('/api/save-score', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify({
                    player_name: playerName,
                    time_seconds: this.victoryTimeSeconds,
                    difficulty: this.currentDifficulty,
                    errors: this.victoryErrors
                })
            });

            const data = await response.json();
            
            if (data.success) {
                document.getElementById('scoreModal').classList.remove('show');
                document.getElementById('victoryTime').textContent = this.victoryTime;
                document.getElementById('victoryErrors').textContent = this.victoryErrors;
                document.getElementById('victoryModal').classList.add('show');
                this.showMessage('Pontuação salva com sucesso!', 'success');
            } else {
                this.showMessage('Erro ao salvar pontuação: ' + data.message, 'error');
            }
        } catch (error) {
            this.showMessage('Erro de conexão: ' + error.message, 'error');
        }
    }

    skipScore() {
        document.getElementById('scoreModal').classList.remove('show');
        document.getElementById('victoryTime').textContent = this.victoryTime;
        document.getElementById('victoryErrors').textContent = this.victoryErrors;
        document.getElementById('victoryModal').classList.add('show');
    }

    async showRanking() {
        document.getElementById('rankingModal').classList.add('show');
        this.rankingPage = 1;
        await this.loadRankings();
    }

    async loadRankings() {
        const limit = 10;
        const offset = (this.rankingPage - 1) * limit;
        const difficulty = this.rankingDifficulty === 'all' ? '' : this.rankingDifficulty;

        try {
            const url = `/api/rankings?difficulty=${difficulty}&limit=${limit}&offset=${offset}`;
            const response = await fetch(url);
            const data = await response.json();

            if (data.success) {
                this.displayRankings(data.data.rankings, data.data.total, limit);
            } else {
                document.getElementById('rankingTableBody').innerHTML = 
                    '<tr><td colspan="5" class="error">Erro ao carregar rankings</td></tr>';
            }
        } catch (error) {
            document.getElementById('rankingTableBody').innerHTML = 
                '<tr><td colspan="5" class="error">Erro de conexão</td></tr>';
        }
    }

    displayRankings(rankings, total, limit) {
        const tbody = document.getElementById('rankingTableBody');
        
        if (rankings.length === 0) {
            tbody.innerHTML = '<tr><td colspan="5" class="empty">Nenhum ranking encontrado</td></tr>';
            document.getElementById('prevPageBtn').disabled = true;
            document.getElementById('nextPageBtn').disabled = true;
            document.getElementById('pageInfo').textContent = 'Página 1';
            return;
        }

        let html = '';
        const startPos = (this.rankingPage - 1) * limit + 1;
        
        rankings.forEach((ranking, index) => {
            const pos = startPos + index;
            const timeStr = this.formatTime(ranking.time_seconds);
            const difficultyStr = 
                ranking.difficulty === 'easy' ? 'Fácil' : 
                ranking.difficulty === 'medium' ? 'Médio' : 'Difícil';
            
            html += `
                <tr>
                    <td>${pos}</td>
                    <td>${ranking.player_name}</td>
                    <td>${timeStr}</td>
                    <td>${ranking.errors}</td>
                    <td>${ranking.score}</td>
                </tr>
            `;
        });

        tbody.innerHTML = html;

        // Update pagination
        const totalPages = Math.ceil(total / limit);
        document.getElementById('pageInfo').textContent = `Página ${this.rankingPage} de ${totalPages}`;
        document.getElementById('prevPageBtn').disabled = this.rankingPage <= 1;
        document.getElementById('nextPageBtn').disabled = this.rankingPage >= totalPages;
    }

    formatTime(seconds) {
        const minutes = Math.floor(seconds / 60);
        const secs = seconds % 60;
        return `${minutes.toString().padStart(2, '0')}:${secs.toString().padStart(2, '0')}`;
    }

    showMessage(text, type = 'info') {
        const message = document.getElementById('message');
        message.textContent = text;
        message.className = `message ${type} show`;
        
        setTimeout(() => {
            message.classList.remove('show');
        }, 3000);
    }
}

// Initialize game when page loads
document.addEventListener('DOMContentLoaded', () => {
    const game = new SudokuGame();
    // Don't auto-start - let user click "Novo Jogo"
});

