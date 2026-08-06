package enterprise

import (
	"FinalProjectPart2/models"
	"context"
	"sync"
	"time"
)

// 6. Делаем структуру предприятия, чтобы можно было работать с Шахтерами и использовать дургие переменные
type Enterprise struct {
	mu            sync.RWMutex
	balance       int
	miners        []models.Miner
	wg            sync.WaitGroup
	ctx           context.Context
	cansel        context.CancelFunc
	howManyMiners map[string]int
	doneCh        chan string
}

// 7. Делаем контруктор для структры enterprise, чтобы можно было "инициализировать" данную структуру
func NewEnterprise() *Enterprise {
	ctx, cansel := context.WithCancel(context.Background())
	return &Enterprise{
		mu:            sync.RWMutex{},
		balance:       0,
		miners:        []models.Miner{},
		wg:            sync.WaitGroup{},
		ctx:           ctx,
		cansel:        cansel,
		howManyMiners: make(map[string]int),
		doneCh:        make(chan string),
	}

}

// 9. Пишем метод пассивного дохода
func (e *Enterprise) passiveIncome() {
	tiker := time.NewTicker(1 * time.Second)
	defer tiker.Stop()

	for {
		select {
		case <-e.ctx.Done():
			return
		case <-tiker.C:
			e.mu.Lock()
			defer e.mu.Unlock()
			e.balance++
		}
	}
}

// 10. Метод для удаления работника
func (e *Enterprise) cleanupWorker() {
	for {
		select {
		case <-e.ctx.Done():
			return
		case id := <-e.doneCh:
			e.removeMinerByID(id)
		}
	}
}

func (e *Enterprise) removeMinerByID(id string) {
	e.mu.Lock()
	defer e.mu.Unlock()

	for i, m := range e.miners {
		if m.Info().ID == id {
			e.miners = append(e.miners[:i], e.miners[i+1:]...)
			break
		}
	}
}

// 8. Делаем метод для найма Шахтера
// func (e *Enterprise) HRMiner(Class string) error {
// 	e.mu.Lock()
// 	defer e.mu.Unlock()
// 	miner, err := models.NewMiner(Class)
// 	if err != nil {
// 		return errors.New("Ошибка, не удалось определить класс шахтера")

// 	}
// 	if e.balance < miner.Price() {
// 		return errors.New("Ошибка, недостаточно денег для покупки шахтера")

// 	}
// 	e.balance -= miner.Price()
// 	e.miners = append(e.miners, miner)
// 	e.howManyMiners[Class]++
// 	go miner.Run(e.ctx)
// 	return nil

// }
