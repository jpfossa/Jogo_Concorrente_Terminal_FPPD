package entities

// Position representa uma posição no tabuleiro
type Position struct {
	X, Y int
}

// TowerSnapshot cópia imutável da torre
type TowerSnapshot struct {
	ID     int
	Pos    Position
	Range  int
	Active bool
}

// EnemySnapshot cópia imutável do inimigo
type EnemySnapshot struct {
	ID      int
	Pos     Position
	Health  int
	MaxHP   int
	Active  bool
	PathIdx int
}

// GameSnapshot estado completo do jogo
type GameSnapshot struct {
	Towers   []TowerSnapshot
	Enemies  []EnemySnapshot
	Gold     int
	Lives    int
	Wave     int
	Score    int
	GameOver bool
	Tick     int
	Message  string
	CursorX  int
	CursorY  int
}

// Command comando do jogador
type Command struct {
	Type string
}

// EnemyUpdate inimigo envia sua posição E SUA VIDA ATUALIZADA
type EnemyUpdate struct {
	EnemyID int
	Pos     Position
	Health  int
	PathIdx int
	Reached bool
	Died    bool
}

// ShotResult torre envia resultado de disparo
type ShotResult struct {
	TowerID int
	EnemyID int
	Damage  int
	Hit     bool
}

// DamageEvent Game Loop envia dano a um inimigo
type DamageEvent struct {
	Damage int
}

// Caminho padrão mais longo e curvo para os inimigos
var DefaultPath = []Position{
	{X: 0, Y: 5},
	{X: 2, Y: 5},
	{X: 4, Y: 5},
	{X: 4, Y: 3},
	{X: 4, Y: 1},
	{X: 7, Y: 1},
	{X: 10, Y: 1},
	{X: 10, Y: 4},
	{X: 10, Y: 7},
	{X: 13, Y: 7},
	{X: 16, Y: 7},
	{X: 20, Y: 7},
	{X: 21, Y: 7},
}
