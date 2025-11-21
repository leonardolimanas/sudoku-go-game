# 🎮 Sudoku Go Game

Um jogo de Sudoku moderno e inovador desenvolvido em Go com uma interface web elegante e responsiva.

## ✨ Características

- 🎨 **Visual Moderno**: Design inovador com gradientes, animações suaves e efeitos visuais
- 🎯 **Três Níveis de Dificuldade**: Fácil, Médio e Difícil
- ⚡ **Backend em Go**: API REST rápida e eficiente
- 📱 **Responsivo**: Funciona perfeitamente em desktop, tablet e mobile
- 🎹 **Controles Intuitivos**: Suporte para mouse, teclado e teclas direcionais
- 📊 **Estatísticas**: Acompanhe seu tempo, erros e progresso
- ✨ **Validação em Tempo Real**: Feedback instantâneo sobre suas jogadas
- 🏆 **Sistema de Vitória**: Animações celebratórias ao completar o puzzle

## 🚀 Como Executar

### Pré-requisitos

- Go 1.21 ou superior
- Git (opcional)

### Instalação

1. Clone ou baixe este repositório:
```bash
cd sudoku-go-game
```

2. Instale as dependências:
```bash
go mod download
```

3. Execute o servidor:
```bash
go run .
```

4. Abra seu navegador e acesse:
```
http://localhost:8080
```

## 📁 Estrutura do Projeto

```
sudoku-go-game/
├── main.go           # Servidor HTTP e API REST
├── sudoku.go         # Lógica do jogo Sudoku
├── go.mod            # Dependências Go
├── static/           # Arquivos estáticos do frontend
│   ├── index.html    # Página principal
│   ├── style.css     # Estilos modernos
│   └── app.js        # Lógica do frontend
└── README.md         # Este arquivo
```

## 🎮 Como Jogar

1. **Selecione a Dificuldade**: Escolha entre Fácil, Médio ou Difícil
2. **Clique em "Novo Jogo"**: Um novo puzzle será gerado
3. **Clique em uma Célula**: Selecione a célula onde deseja inserir um número
4. **Digite um Número**: Use o teclado numérico (1-9) ou clique nos botões na parte inferior
5. **Complete o Puzzle**: Preencha todas as células seguindo as regras do Sudoku
6. **Use "Limpar"**: Remova seus números e tente novamente
7. **Use "Resolver"**: Veja a solução completa (apenas para referência)

### Atalhos do Teclado

- **Números 1-9**: Insere o número na célula selecionada
- **Delete/Backspace**: Remove o número da célula selecionada
- **Setas Direcionais**: Move a seleção entre as células
- **Mouse**: Clique em qualquer célula editável para selecioná-la

## 🔧 API Endpoints

O backend fornece os seguintes endpoints:

### `POST /api/new-game`
Cria um novo jogo de Sudoku.

**Request:**
```json
{
  "difficulty": "easy" | "medium" | "hard"
}
```

**Response:**
```json
{
  "success": true,
  "data": {
    "gameId": "string",
    "puzzle": [[9x9 array]],
    "player": [[9x9 array]],
    "difficulty": "string"
  }
}
```

### `POST /api/move`
Faz uma jogada no tabuleiro.

**Request:**
```json
{
  "gameId": "string",
  "move": {
    "row": 0-8,
    "col": 0-8,
    "num": 1-9
  }
}
```

**Response:**
```json
{
  "success": true,
  "data": {
    "player": [[9x9 array]],
    "complete": false
  }
}
```

### `POST /api/validate`
Valida se uma jogada é válida.

### `POST /api/solve`
Retorna a solução completa do puzzle.

## 🎨 Tecnologias Utilizadas

- **Backend**: Go 1.21, Gorilla Mux
- **Frontend**: HTML5, CSS3 (com animações), JavaScript (ES6+)
- **Algoritmos**: Backtracking para geração e resolução de puzzles

## 🔍 Algoritmo

O jogo usa:
- **Geração de Puzzles**: Preenche as caixas diagonais 3x3 primeiro, depois usa backtracking para completar o resto
- **Validação**: Verifica se cada movimento segue as regras do Sudoku
- **Remoção de Números**: Remove números baseado na dificuldade, garantindo solução única

## 📝 Licença

Este projeto é open source e está disponível sob a licença MIT.

## 🤝 Contribuindo

Contribuições são bem-vindas! Sinta-se à vontade para:
- Reportar bugs
- Sugerir novas funcionalidades
- Enviar pull requests

## 🎯 Melhorias Futuras

- [ ] Sistema de pontuação
- [ ] Ranking de melhores tempos
- [ ] Mais níveis de dificuldade
- [ ] Temas visuais alternativos
- [ ] Modo multiplayer
- [ ] Dicas automáticas

---

Desenvolvido com ❤️ usando Go e tecnologias web modernas.

