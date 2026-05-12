package main

import (
	"fmt"
	"tower-defense-concurrent/internal/game"
)

func main() {
	fmt.Print("\033[2J\033[H")
	g := game.NewGame()
	g.Run()
	fmt.Println("\n✓ Jogo encerrado. Obrigado por jogar!")
}
