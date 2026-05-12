package entities

import "time"

type Tower struct {
	ID    int
	Pos   Position
	Range int
}

// RunTowerGoroutine — ENTIDADE AUTÔNOMA #1
func RunTowerGoroutine(
	tower Tower,
	gameStateCh <-chan GameSnapshot,
	shotResultsCh chan<- ShotResult,
	shutdownCh <-chan struct{},
	doneCh chan<- struct{},
) {
	defer func() { doneCh <- struct{}{} }()

	// Torre atira MAIS RÁPIDO: a cada 350ms
	fireTicker := time.NewTicker(350 * time.Millisecond)
	defer fireTicker.Stop()

	var latestState GameSnapshot
	hasState := false

	for {
		select {
		case state := <-gameStateCh:
			latestState = state
			hasState = true

		case <-fireTicker.C:
			if hasState {
				target := findTarget(tower, latestState.Enemies)
				if target != nil && target.Health > 0 {
					select {
					case shotResultsCh <- ShotResult{
						TowerID: tower.ID,
						EnemyID: target.ID,
						Damage:  45, // Grande dano base
						Hit:     true,
					}:
					default:
					}
				}
			}

		case <-shutdownCh:
			return
		}
	}
}

func findTarget(tower Tower, enemies []EnemySnapshot) *EnemySnapshot {
	var best *EnemySnapshot
	bestProgress := -1

	for i := range enemies {
		e := &enemies[i]
		if !e.Active || e.Health <= 0 {
			continue // Não atira em morto ou inativo
		}

		dx := e.Pos.X - tower.Pos.X
		dy := e.Pos.Y - tower.Pos.Y
		if dx < 0 { dx = -dx }
		if dy < 0 { dy = -dy }
		dist := dx + dy

		if dist <= tower.Range && e.PathIdx > bestProgress {
			bestProgress = e.PathIdx
			best = e
		}
	}
	return best
}
