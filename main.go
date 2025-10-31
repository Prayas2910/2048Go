package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"runtime"

	// "strconv"
	"strings"
	"time"
)

// Colors for different tile values
var colors = map[int]string{
	0:     "\033[48;5;234m", // Dark gray for empty
	2:     "\033[48;5;223m", // Light yellow
	4:     "\033[48;5;215m", // Orange
	8:     "\033[48;5;209m", // Dark orange
	16:    "\033[48;5;203m", // Red
	32:    "\033[48;5;198m", // Pink
	64:    "\033[48;5;160m", // Dark red
	128:   "\033[48;5;220m", // Yellow
	256:   "\033[48;5;226m", // Bright yellow
	512:   "\033[48;5;227m", // Light yellow
	1024:  "\033[48;5;228m", // Pale yellow
	2048:  "\033[48;5;229m", // Very pale yellow
	4096:  "\033[48;5;51m",  // Cyan
	8192:  "\033[48;5;45m",  // Light blue
	16384: "\033[48;5;39m",  // Blue
	32768: "\033[48;5;33m",  // Dark blue
	65536: "\033[48;5;21m",  // Very dark blue
}

var textColors = map[int]string{
	0:     "\033[38;5;234m", // Dark text for light backgrounds
	2:     "\033[38;5;232m",
	4:     "\033[38;5;232m",
	8:     "\033[38;5;232m",
	16:    "\033[38;5;232m",
	32:    "\033[38;5;232m",
	64:    "\033[38;5;232m",
	128:   "\033[38;5;232m",
	256:   "\033[38;5;232m",
	512:   "\033[38;5;232m",
	1024:  "\033[38;5;232m",
	2048:  "\033[38;5;232m",
	4096:  "\033[38;5;232m",
	8192:  "\033[38;5;232m",
	16384: "\033[38;5;255m", // Light text for dark backgrounds
	32768: "\033[38;5;255m",
	65536: "\033[38;5;255m",
}

const (
	reset = "\033[0m"
	bold  = "\033[1m"
)

type Game struct {
	board      [4][4]int
	score      int
	bestScore  int
	gameOver   bool
	gameWon    bool
	moved      bool
	moves      int
	startTime  time.Time
}

func NewGame() *Game {
	game := &Game{
		startTime: time.Now(),
	}
	game.addRandomTile()
	game.addRandomTile()
	return game
}

func (g *Game) addRandomTile() {
	var emptyCells [][2]int
	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			if g.board[i][j] == 0 {
				emptyCells = append(emptyCells, [2]int{i, j})
			}
		}
	}

	if len(emptyCells) == 0 {
		return
	}

	cell := emptyCells[rand.Intn(len(emptyCells))]
	
	// Animation effect for new tile
	g.board[cell[0]][cell[1]] = -1 // Mark as new
	g.display()
	time.Sleep(100 * time.Millisecond)
	
	value := 2
	if rand.Float64() < 0.1 {
		value = 4
	}
	
	g.board[cell[0]][cell[1]] = value
}

func (g *Game) display() {
	clearScreen()
	
	// Header with gradient colors
	fmt.Printf("\033[38;5;213m%s╔══════════════════════════════════════╗%s\n", bold, reset)
	fmt.Printf("\033[38;5;219m%s║             🎮 2048 GAME 🎮           ║%s\n", bold, reset)
	fmt.Printf("\033[38;5;213m╠══════════════════════════════════════╣%s\n", reset)
	
	// Score and stats
	duration := time.Since(g.startTime).Round(time.Second)
	fmt.Printf("\033[38;5;219m║ 🏆 Score: %-6d ", g.score)
	fmt.Printf("🏅 Best: %-6d ", g.bestScore)
	fmt.Printf("⏱️  %-8s ║%s\n", duration.String(), reset)
	fmt.Printf("\033[38;5;213m║ 📊 Moves: %-6d ", g.moves)
	fmt.Printf("🎯 Goal: 2048    ")
	fmt.Printf("🕹️  Controls: WASD ║%s\n", reset)
	fmt.Printf("\033[38;5;213m╚══════════════════════════════════════╝%s\n\n", reset)

	// Game board
	for i := 0; i < 4; i++ {
		fmt.Print("    ")
		for j := 0; j < 4; j++ {
			color := colors[0]
			textColor := textColors[0]
			if g.board[i][j] > 0 {
				color = colors[g.board[i][j]]
				textColor = textColors[g.board[i][j]]
			}
			fmt.Printf("%s%s╔══════╗%s", color, textColor, reset)
		}
		fmt.Println()
		
		fmt.Print("    ")
		for j := 0; j < 4; j++ {
			color := colors[0]
			textColor := textColors[0]
			value := g.board[i][j]
			if value > 0 {
				color = colors[value]
				textColor = textColors[value]
			}
			
			fmt.Printf("%s%s║", color, textColor)
			if value == 0 {
				fmt.Print("      ")
			} else if value == -1 {
				fmt.Print("  💫  ") // Sparkle for new tiles
			} else {
				// Center the number with emoji for certain values
				displayValue := fmt.Sprintf("%d", value)
				switch value {
				case 2048:
					displayValue = "🎊"
				case 1024:
					displayValue = "🌟"
				case 512:
					displayValue = "💎"
				case 256:
					displayValue = "🔥"
				}
				
				if len(displayValue) == 1 {
					fmt.Printf("  %s  ", displayValue)
				} else if len(displayValue) == 2 || len(displayValue) == 3 {
					fmt.Printf(" %s ", displayValue)
				} else {
					fmt.Printf(" %s", displayValue)
				}
			}
			fmt.Print("║")
		}
		fmt.Println(reset)
		
		fmt.Print("    ")
		for j := 0; j < 4; j++ {
			color := colors[0]
			textColor := textColors[0]
			if g.board[i][j] > 0 {
				color = colors[g.board[i][j]]
				textColor = textColors[g.board[i][j]]
			}
			fmt.Printf("%s%s╚══════╝%s", color, textColor, reset)
		}
		fmt.Println()
	}
	
	fmt.Println()
	
	// Footer messages
	if g.gameWon {
		fmt.Printf("\033[38;5;46m%s🎉 CONGRATULATIONS! You reached 2048! 🎉%s\n", bold, reset)
		fmt.Printf("\033[38;5;51m   Continue playing or press 'Q' to quit%s\n\n", reset)
	}
	
	if g.gameOver {
		fmt.Printf("\033[38;5;196m%s💀 GAME OVER! No more moves possible! 💀%s\n", bold, reset)
		fmt.Printf("\033[38;5;208m   Press 'R' to restart or 'Q' to quit%s\n\n", reset)
	}
	
	// Controls guide
	fmt.Printf("\033[38;5;156m%sControls:%s\n", bold, reset)
	fmt.Printf("\033[38;5;159m   🠕 W/↑  🠔 A/←  🠗 S/↓  🠖 D/ →   R: Restart  Q: Quit%s\n", reset)
	fmt.Printf("\033[38;5;183m%sEnter your move: %s", bold, reset)
}

func (g *Game) move(direction string) {
	g.moved = false
	oldBoard := g.board
	
	switch direction {
	case "up", "w":
		g.moveUp()
	case "down", "s":
		g.moveDown()
	case "left", "a":
		g.moveLeft()
	case "right", "d":
		g.moveRight()
	}
	
	if g.moved {
		g.moves++
		// Show move animation
		g.animateMove(oldBoard)
		g.addRandomTile()
		g.checkGameStatus()
		
		// Update best score
		if g.score > g.bestScore {
			g.bestScore = g.score
		}
	}
}

func (g *Game) animateMove(oldBoard [4][4]int) {
	// Simple animation by displaying intermediate states
	for step := 0; step < 3; step++ {
		clearScreen()
		g.displayTransition(oldBoard, g.board, step, 3)
		time.Sleep(50 * time.Millisecond)
	}
}

func (g *Game) displayTransition(old, new [4][4]int, step, total int) {
	// This would show a smooth transition between moves
	// For simplicity, we'll just show the final board
	g.display()
}

func (g *Game) moveUp() {
	for j := 0; j < 4; j++ {
		for i := 0; i < 3; i++ {
			if g.board[i][j] != 0 {
				for k := i + 1; k < 4; k++ {
					if g.board[k][j] != 0 {
						if g.board[i][j] == g.board[k][j] {
							g.board[i][j] *= 2
							g.score += g.board[i][j]
							g.board[k][j] = 0
							g.moved = true
						}
						break
					}
				}
			}
		}
		
		for i := 0; i < 4; i++ {
			if g.board[i][j] == 0 {
				for k := i + 1; k < 4; k++ {
					if g.board[k][j] != 0 {
						g.board[i][j] = g.board[k][j]
						g.board[k][j] = 0
						g.moved = true
						break
					}
				}
			}
		}
	}
}

func (g *Game) moveDown() {
	for j := 0; j < 4; j++ {
		for i := 3; i > 0; i-- {
			if g.board[i][j] != 0 {
				for k := i - 1; k >= 0; k-- {
					if g.board[k][j] != 0 {
						if g.board[i][j] == g.board[k][j] {
							g.board[i][j] *= 2
							g.score += g.board[i][j]
							g.board[k][j] = 0
							g.moved = true
						}
						break
					}
				}
			}
		}
		
		for i := 3; i >= 0; i-- {
			if g.board[i][j] == 0 {
				for k := i - 1; k >= 0; k-- {
					if g.board[k][j] != 0 {
						g.board[i][j] = g.board[k][j]
						g.board[k][j] = 0
						g.moved = true
						break
					}
				}
			}
		}
	}
}

func (g *Game) moveLeft() {
	for i := 0; i < 4; i++ {
		for j := 0; j < 3; j++ {
			if g.board[i][j] != 0 {
				for k := j + 1; k < 4; k++ {
					if g.board[i][k] != 0 {
						if g.board[i][j] == g.board[i][k] {
							g.board[i][j] *= 2
							g.score += g.board[i][j]
							g.board[i][k] = 0
							g.moved = true
						}
						break
					}
				}
			}
		}
		
		for j := 0; j < 4; j++ {
			if g.board[i][j] == 0 {
				for k := j + 1; k < 4; k++ {
					if g.board[i][k] != 0 {
						g.board[i][j] = g.board[i][k]
						g.board[i][k] = 0
						g.moved = true
						break
					}
				}
			}
		}
	}
}

func (g *Game) moveRight() {
	for i := 0; i < 4; i++ {
		for j := 3; j > 0; j-- {
			if g.board[i][j] != 0 {
				for k := j - 1; k >= 0; k-- {
					if g.board[i][k] != 0 {
						if g.board[i][j] == g.board[i][k] {
							g.board[i][j] *= 2
							g.score += g.board[i][j]
							g.board[i][k] = 0
							g.moved = true
						}
						break
					}
				}
			}
		}
		
		for j := 3; j >= 0; j-- {
			if g.board[i][j] == 0 {
				for k := j - 1; k >= 0; k-- {
					if g.board[i][k] != 0 {
						g.board[i][j] = g.board[i][k]
						g.board[i][k] = 0
						g.moved = true
						break
					}
				}
			}
		}
	}
}

func (g *Game) checkGameStatus() {
	// Check for win
	if !g.gameWon {
		for i := 0; i < 4; i++ {
			for j := 0; j < 4; j++ {
				if g.board[i][j] == 2048 {
					g.gameWon = true
					// Celebration effect
					g.celebrateWin()
					return
				}
			}
		}
	}
	
	// Check for game over
	hasEmpty := false
	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			if g.board[i][j] == 0 {
				hasEmpty = true
				break
			}
		}
		if hasEmpty {
			break
		}
	}
	
	if hasEmpty {
		g.gameOver = false
		return
	}
	
	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			if j < 3 && g.board[i][j] == g.board[i][j+1] {
				return
			}
			if i < 3 && g.board[i][j] == g.board[i+1][j] {
				return
			}
		}
	}
	
	g.gameOver = true
}

func (g *Game) celebrateWin() {
	// Flash the screen a few times
	for i := 0; i < 3; i++ {
		clearScreen()
		fmt.Printf("\033[48;5;46m%s\n", strings.Repeat(" ", 1000))
		time.Sleep(200 * time.Millisecond)
		clearScreen()
		g.display()
		time.Sleep(200 * time.Millisecond)
	}
}

func (g *Game) reset() {
	g.board = [4][4]int{}
	g.score = 0
	g.moves = 0
	g.gameOver = false
	g.gameWon = false
	g.startTime = time.Now()
	g.addRandomTile()
	g.addRandomTile()
}

func clearScreen() {
	switch runtime.GOOS {
	case "linux", "darwin":
		cmd := exec.Command("clear")
		cmd.Stdout = os.Stdout
		cmd.Run()
	case "windows":
		cmd := exec.Command("cmd", "/c", "cls")
		cmd.Stdout = os.Stdout
		cmd.Run()
	default:
		fmt.Println("\n\n\n\n\n\n\n\n\n\n")
	}
}

func getInput() string {
	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	return strings.TrimSpace(strings.ToLower(input))
}

func main() {
	rand.Seed(time.Now().UnixNano())
	
	// Check if terminal supports colors
	fmt.Printf("\033[38;5;213m%s🎮 Welcome to Colorful 2048! 🎮%s\n", bold, reset)
	fmt.Printf("\033[38;5;159mGet ready to play the most vibrant 2048 game!%s\n\n", reset)
	fmt.Printf("\033[38;5;183mPress Enter to start...%s", reset)
	getInput()
	
	game := NewGame()
	
	for {
		game.display()
		
		if game.gameOver {
			input := getInput()
			if input == "q" {
				break
			} else if input == "r" {
				game.reset()
				continue
			}
		}
		
		input := getInput()
		
		switch input {
		case "w", "a", "s", "d":
			game.move(input)
		case "q", "quit":
			fmt.Printf("\033[38;5;219m%sThanks for playing! Final Score: %d%s\n", bold, game.score, reset)
			return
		case "r", "restart":
			game.reset()
		default:
			fmt.Printf("\033[38;5;196mInvalid input! Use W/A/S/D to move.%s\n", reset)
			fmt.Printf("\033[38;5;208mPress Enter to continue...%s", reset)
			getInput()
		}
	}
}