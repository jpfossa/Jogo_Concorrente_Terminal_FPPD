package entities

import "time"

type Enemy struct {
	ID      int
	Pos     Position
	Health  int
	MaxHP   int
	Speed   int
	PathIdx int
}

func RunEnemyGoroutine(
	enemy Enemy,
	updatesCh chan<- EnemyUpdate,
	damageCh <-chan DamageEvent,
	shutdownCh <-chan struct{},
	doneCh chan<- struct{},
) {
	defer func() { doneCh <- struct{}{} }()

	ticker := time.NewTicker(time.Duration(enemy.Speed) * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if enemy.PathIdx < len(DefaultPath) {
				enemy.Pos = DefaultPath[enemy.PathIdx]
				enemy.PathIdx++
				select {
				case updatesCh <- EnemyUpdate{
					EnemyID: enemy.ID,
					Pos:     enemy.Pos,
					Health:  enemy.Health,
					PathIdx: enemy.PathIdx,
				}:
				default:
				}
			} else {
				select {
				case updatesCh <- EnemyUpdate{EnemyID: enemy.ID, Reached: true}:
				default:
				}
				return
			}

		case dmg := <-damageCh:
			enemy.Health -= dmg.Damage
			if enemy.Health <= 0 {
				select {
				case updatesCh <- EnemyUpdate{EnemyID: enemy.ID, Died: true}:
				default:
				}
				return // Morreu, encerra goroutine
			} else {
				// MUITO IMPORTANTE: Envia feedback imediato de vida pra UI!
				select {
				case updatesCh <- EnemyUpdate{
					EnemyID: enemy.ID,
					Pos:     enemy.Pos,
					Health:  enemy.Health,
					PathIdx: enemy.PathIdx,
				}:
				default:
				}
			}

		case <-shutdownCh:
			return
		}
	}
}
