package ui

import (
	"fmt"
	"strings"
	"tower-defense-concurrent/internal/entities"
)

const (
	BoardW = 22
	BoardH = 10

	Reset  = "\033[0m"
	Clear  = "\033[2J"
	Home   = "\033[H"
	Red    = "\033[31m"
	Green  = "\033[32m"
	Yellow = "\033[33m"
	Blue   = "\033[34m"
	Purple = "\033[35m"
	Cyan   = "\033[36m"
	White  = "\033[37m"
	Bold   = "\033[1m"
)

func RunRendererGoroutine(
	stateUpdatesCh <-chan entities.GameSnapshot,
	shutdownCh <-chan struct{},
	doneCh chan<- struct{},
) {
	defer func() {
		doneCh <- struct{}{}
		fmt.Print(Reset)
		fmt.Print("\033[?25h") 
	}()

	fmt.Print("\033[?25l") 

	for {
		select {
		case state, ok := <-stateUpdatesCh:
			if !ok { return }
			draw(state)
		case <-shutdownCh:
			return
		}
	}
}

func draw(s entities.GameSnapshot) {
	fmt.Print(Clear + Home)

	fmt.Printf("%s╔══════════════════════════════════════════════╗%s\n", Bold+Cyan, Reset)
	fmt.Printf("%s║         TOWER DEFENSE CONCORRENTE            ║%s\n", Bold+Cyan, Reset)
	fmt.Printf("%s╚══════════════════════════════════════════════╝%s\n", Bold+Cyan, Reset)

	board := make([][]string, BoardH)
	for i := range board {
		board[i] = make([]string, BoardW)
		for j := range board[i] { board[i][j] = " " }
	}

	for i, p := range entities.DefaultPath {
		if inBounds(p) {
			if i == len(entities.DefaultPath)-1 {
				board[p.Y][p.X] = fmt.Sprintf("%s✦%s", Yellow+Bold, Reset)
			} else if i == 0 {
				board[p.Y][p.X] = fmt.Sprintf("%s➦%s", White+Bold, Reset)
			} else {
				board[p.Y][p.X] = fmt.Sprintf("%s·%s", White, Reset)
			}
		}
	}

	for _, t := range s.Towers {
		if t.Active && inBounds(t.Pos) {
			board[t.Pos.Y][t.Pos.X] = fmt.Sprintf("%sT%s", Green+Bold, Reset)
		}
	}

	for _, e := range s.Enemies {
		if e.Active && e.Health > 0 && inBounds(e.Pos) {
			color := Red
			if e.Health > e.MaxHP*2/3 { color = Yellow }
			board[e.Pos.Y][e.Pos.X] = fmt.Sprintf("%sE%s", color+Bold, Reset)
		}
	}

	if inBounds(entities.Position{X: s.CursorX, Y: s.CursorY}) {
		cur := board[s.CursorY][s.CursorX]
		board[s.CursorY][s.CursorX] = fmt.Sprintf("%s%s%s", Blue+Bold, cur, Reset)
		if cur == " " {
			board[s.CursorY][s.CursorX] = fmt.Sprintf("%s█%s", Blue, Reset)
		}
	}

	sep := strings.Repeat("──", BoardW+1)
	fmt.Printf("┌%s┐\n", sep)
	for i := 0; i < BoardH; i++ {
		fmt.Printf("│")
		for j := 0; j < BoardW; j++ {
			if j == s.CursorX && i == s.CursorY {
				fmt.Printf("[%s]", board[i][j])
			} else {
				fmt.Printf(" %s ", board[i][j])
			}
		}
		fmt.Printf("│\n")
	}
	fmt.Printf("└%s┘\n", sep)

	lColor := Green
	if s.Lives <= 3 { lColor = Red + Bold } else if s.Lives <= 6 { lColor = Yellow }

	fmt.Printf("\n %sOnda:%s %-4d %sVidas:%s %s%-2d%s  %sOuro:%s %s%-5d%s %sScore:%s %-7d\n",
		Bold, Reset, s.Wave,
		Bold, Reset, lColor, s.Lives, Reset,
		Bold, Reset, Cyan, s.Gold, Reset,
		Bold, Reset, s.Score,
	)

	fmt.Printf(" %sT%s=Torre  %sE%s=Inimigo  %s·%s=Caminho  %s✦%s=Base  %s█%s=Cursor\n",
		Green+Bold, Reset, Red+Bold, Reset, White, Reset, Yellow+Bold, Reset, Blue, Reset,
	)

	if s.Message != "" {
		fmt.Printf("\n %s▶ %s%s\n", Purple+Bold, s.Message, Reset)
	}

	fmt.Printf("\n %s[W/A/S/D] Mover %s|%s [T] Construir (-50g) %s|%s [R] Remover (+25g) %s|%s [Q] Quit%s\n", 
		Cyan, Reset, Cyan, Reset, Cyan, Reset, Cyan, Reset)

	// Tabela visual das entidades na base da tela
	shown := 0
	fmt.Printf("\n INIMIGOS VIVOS (Top 4 HP):\n")
	for _, e := range s.Enemies {
		if e.Active && e.Health > 0 && shown < 4 {
			fmt.Printf("  %sE%d%s: [%s]\n", Red+Bold, e.ID, Reset, hpBar(e.Health, e.MaxHP))
			shown++
		}
	}

	if s.GameOver {
		fmt.Printf("\n%s%s╔═══════════════════════════════════════╗%s\n", Bold, Red, Reset)
		fmt.Printf("%s%s║           !!!  GAME OVER  !!!         ║%s\n", Bold, Red, Reset)
		fmt.Printf("%s%s║         Score final: %-6d            ║%s\n", Bold, Red, s.Score, Reset)
		fmt.Printf("%s%s╚═══════════════════════════════════════╝%s\n", Bold, Red, Reset)
	}
}

func inBounds(p entities.Position) bool {
	return p.X >= 0 && p.X < BoardW && p.Y >= 0 && p.Y < BoardH
}

func hpBar(hp, max int) string {
	if max == 0 { return "" }
	w := 15
	filled := hp * w / max
	if filled <= 0 && hp > 0 { filled = 1 }
	if filled < 0 { filled = 0 }

	color := Green
	if hp < max/2 { color = Yellow }
	if hp < max/4 { color = Red }
	return fmt.Sprintf("%s%s%s%s%s", color, strings.Repeat("█", filled), Reset, strings.Repeat("░", w-filled), Reset)
}
