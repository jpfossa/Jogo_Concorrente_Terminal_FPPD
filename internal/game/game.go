package game

import (
	"fmt"
	"sync"
	"time"
	"tower-defense-concurrent/internal/entities"
	"tower-defense-concurrent/internal/input"
	"tower-defense-concurrent/internal/ui"
)

const (
	BoardW      = 22
	BoardH      = 10
	TowerCost   = 50
	TowerRefund = 25
)

type gameEnemy struct {
	snap     entities.EnemySnapshot
	damageCh chan entities.DamageEvent
}

type gameTower struct {
	snap        entities.TowerSnapshot
	gameStateCh chan entities.GameSnapshot
}

type Game struct {
	commandsCh        chan entities.Command
	updatesCh         chan entities.EnemyUpdate
	shotResultsCh     chan entities.ShotResult
	stateSnapshotCh   chan entities.GameSnapshot
	shutdownCh        chan struct{}

	towers  []*gameTower
	enemies []*gameEnemy

	gold     int
	lives    int
	wave     int
	score    int
	tick     int
	gameOver bool
	message  string

	cursorX     int
	cursorY     int
	nextTowerID int
	nextEnemyID int

	shutdownOnce sync.Once
	wg           sync.WaitGroup
}

func NewGame() *Game {
	return &Game{
		commandsCh:        make(chan entities.Command, 20),
		updatesCh:         make(chan entities.EnemyUpdate, 200),
		shotResultsCh:     make(chan entities.ShotResult, 200),
		stateSnapshotCh:   make(chan entities.GameSnapshot, 1),
		shutdownCh:        make(chan struct{}),
		gold:              150,
		lives:             10,
		wave:              1,
		nextTowerID:       1,
		nextEnemyID:       1,
		cursorX:           BoardW / 2,
		cursorY:           BoardH / 2,
	}
}

func (g *Game) RequestShutdown() {
	g.triggerShutdown()
}

func (g *Game) Run() {
	input.EnableRaw()
	defer input.DisableRaw()

	g.wg.Add(1)
	go g.runInputHandler()

	rendererDoneCh := make(chan struct{}, 1)
	g.wg.Add(1)
	go func() {
		defer g.wg.Done()
		ui.RunRendererGoroutine(g.stateSnapshotCh, g.shutdownCh, rendererDoneCh)
	}()

	g.spawnWave()
	g.runGameLoop()

	g.wg.Wait()
}

func (g *Game) runInputHandler() {
	defer g.wg.Done()
	for {
		select {
		case <-g.shutdownCh: return
		default:
		}

		key, err := input.ReadKey()
		if err != nil { return }

		var cmd entities.Command
		switch key {
		case "up": cmd = entities.Command{Type: "cursor_up"}
		case "down": cmd = entities.Command{Type: "cursor_down"}
		case "left": cmd = entities.Command{Type: "cursor_left"}
		case "right": cmd = entities.Command{Type: "cursor_right"}
		case "t": cmd = entities.Command{Type: "place_tower"}
		case "r": cmd = entities.Command{Type: "remove_tower"}
		case "q", "ctrl+c", "esc": g.triggerShutdown(); return
		default: continue
		}

		select {
		case g.commandsCh <- cmd:
		case <-g.shutdownCh: return
		}
	}
}

func (g *Game) runGameLoop() {
	gameTicker := time.NewTicker(100 * time.Millisecond) // 10 FPS
	defer gameTicker.Stop()

	// Aumentado cooldown entre ondas p/ você respirar
	waveSpawner := time.NewTicker(10 * time.Second)
	defer waveSpawner.Stop()

	for {
		select {
		case cmd := <-g.commandsCh:
			g.handleCommand(cmd)

		case update := <-g.updatesCh:
			g.handleEnemyUpdate(update)

		case shot := <-g.shotResultsCh:
			g.handleShotResult(shot)

		case <-gameTicker.C:
			g.tick++
			g.broadcastStateToTowers()
			g.sendSnapshotToRenderer()
			if g.gameOver {
				time.Sleep(3 * time.Second)
				g.triggerShutdown()
				return
			}

		case <-waveSpawner.C:
			if !g.gameOver {
				g.spawnWave()
			}

		case <-g.shutdownCh:
			return
		}
	}
}

func (g *Game) handleCommand(cmd entities.Command) {
	switch cmd.Type {
	case "cursor_up": if g.cursorY > 0 { g.cursorY-- }
	case "cursor_down": if g.cursorY < BoardH-1 { g.cursorY++ }
	case "cursor_left": if g.cursorX > 0 { g.cursorX-- }
	case "cursor_right": if g.cursorX < BoardW-1 { g.cursorX++ }
	case "place_tower": g.tryPlaceTower()
	case "remove_tower": g.tryRemoveTower()
	}
}

func (g *Game) tryPlaceTower() {
	pos := entities.Position{X: g.cursorX, Y: g.cursorY}
	for _, p := range entities.DefaultPath {
		if p == pos {
			g.message = "✗ Não pode construir sobre o caminho!"
			return
		}
	}
	for _, t := range g.towers {
		if t.snap.Active && t.snap.Pos == pos {
			g.message = "✗ Já existe uma torre aqui!"
			return
		}
	}
	if g.gold < TowerCost {
		g.message = fmt.Sprintf("✗ Ouro insuficiente! Precisa de %d.", TowerCost)
		return
	}

	g.gold -= TowerCost
	g.spawnTower(pos)
	g.message = fmt.Sprintf("✓ T%d construída! Ouro: %d", g.nextTowerID-1, g.gold)
}

func (g *Game) tryRemoveTower() {
	pos := entities.Position{X: g.cursorX, Y: g.cursorY}
	for _, t := range g.towers {
		if t.snap.Active && t.snap.Pos == pos {
			t.snap.Active = false
			g.gold += TowerRefund
			g.message = fmt.Sprintf("✓ T%d vendida! +%dg. Total: %d", t.snap.ID, TowerRefund, g.gold)
			return
		}
	}
	g.message = "✗ Nenhuma torre para remover aqui."
}

func (g *Game) handleEnemyUpdate(update entities.EnemyUpdate) {
	for _, e := range g.enemies {
		if e.snap.ID != update.EnemyID { continue }

		if update.Died {
			e.snap.Active = false
			e.snap.Health = 0
			reward := 10 + g.wave*2
			g.score += 15 + g.wave
			g.gold += reward
			// Feedback de morte confirmada
			g.message = fmt.Sprintf("☠ Inimigo E%d morreu! +%dg", update.EnemyID, reward)
		} else if update.Reached {
			e.snap.Active = false
			g.lives--
			g.message = fmt.Sprintf("✗ E%d vazou! Vidas: %d", update.EnemyID, g.lives)
			if g.lives <= 0 {
				g.lives = 0
				g.gameOver = true
			}
		} else {
			// AQUI É A CORREÇÃO: Atualiza vida e posição a cada passo e dano
			e.snap.Pos = update.Pos
			e.snap.PathIdx = update.PathIdx
			e.snap.Health = update.Health
		}
		break
	}
}

func (g *Game) handleShotResult(shot entities.ShotResult) {
	if !shot.Hit { return }

	// Feedback de disparo explícito para o jogador ver
	g.message = fmt.Sprintf("💥 T%d atirou em E%d (-%d HP)", shot.TowerID, shot.EnemyID, shot.Damage)

	for _, e := range g.enemies {
		if e.snap.ID == shot.EnemyID && e.snap.Active {
			select {
			case e.damageCh <- entities.DamageEvent{Damage: shot.Damage}:
			default:
			}
			break
		}
	}
}

// ... métodos restantes inalterados (snapshot, broadcast, spawn) ...

func (g *Game) broadcastStateToTowers() {
	snap := g.buildSnapshot()
	for _, t := range g.towers {
		if !t.snap.Active { continue }
		select {
		case t.gameStateCh <- snap:
		default:
		}
	}
}

func (g *Game) sendSnapshotToRenderer() {
	snap := g.buildSnapshot()
	select {
	case g.stateSnapshotCh <- snap:
	default:
	}
}

func (g *Game) buildSnapshot() entities.GameSnapshot {
	towers := make([]entities.TowerSnapshot, len(g.towers))
	for i, t := range g.towers { towers[i] = t.snap }
	enemies := make([]entities.EnemySnapshot, len(g.enemies))
	for i, e := range g.enemies { enemies[i] = e.snap }

	snap := entities.GameSnapshot{
		Towers:   towers,
		Enemies:  enemies,
		Gold:     g.gold,
		Lives:    g.lives,
		Wave:     g.wave,
		Score:    g.score,
		GameOver: g.gameOver,
		Tick:     g.tick,
		Message:  g.message,
		CursorX:  g.cursorX,
		CursorY:  g.cursorY,
	}
	return snap
}

func (g *Game) spawnTower(pos entities.Position) {
	id := g.nextTowerID
	g.nextTowerID++
	tower := entities.Tower{ ID: id, Pos: pos, Range: 5 } // Buff de Range para 5

	gameStateCh := make(chan entities.GameSnapshot, 1)
	doneCh := make(chan struct{}, 1)

	gt := &gameTower{ snap: entities.TowerSnapshot{ID: id, Pos: pos, Range: tower.Range, Active: true}, gameStateCh: gameStateCh }
	g.towers = append(g.towers, gt)

	g.wg.Add(1)
	go func() { defer g.wg.Done(); entities.RunTowerGoroutine(tower, gameStateCh, g.shotResultsCh, g.shutdownCh, doneCh) }()
}

func (g *Game) spawnEnemy(speed, hp int) {
	id := g.nextEnemyID
	g.nextEnemyID++
	enemy := entities.Enemy{ ID: id, Pos: entities.DefaultPath[0], Health: hp, MaxHP: hp, Speed: speed, PathIdx: 0 }

	damageCh := make(chan entities.DamageEvent, 10)
	doneCh := make(chan struct{}, 1)

	ge := &gameEnemy{ snap: entities.EnemySnapshot{ID: id, Pos: enemy.Pos, Health: hp, MaxHP: hp, Active: true, PathIdx: 0}, damageCh: damageCh }
	g.enemies = append(g.enemies, ge)

	g.wg.Add(1)
	go func() { defer g.wg.Done(); entities.RunEnemyGoroutine(enemy, g.updatesCh, damageCh, g.shutdownCh, doneCh) }()
}

func (g *Game) spawnWave() {
	w := g.wave
	count := 2 + w*2
	speed := 1200 - w*80  // Início bem lento, fica rápido depois
	if speed < 250 { speed = 250 }
	hp := 80 + w*40       // Vida escala bem

	for i := 0; i < count; i++ { g.spawnEnemy(speed, hp) }

	g.message = fmt.Sprintf(">>> ONDA %d! %d inimigos | Vel:%dms | HP:%d <<<", w, count, speed, hp)
	g.wave++
}

func (g *Game) triggerShutdown() {
	g.shutdownOnce.Do(func() { close(g.shutdownCh) })
}
