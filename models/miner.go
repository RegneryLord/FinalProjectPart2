package models

import (
	"context"
	"time"

	"crypto/rand"
	"errors"
)

// интерфейс — это набор действий (методов), которые должен уметь выполнять объект.
// Run — это действие «запустить добычу угля».
// Info — это действие «предоставить отчёт о себе».
// Любая структура, которая реализует эти два метода, автоматически становится «шахтёром» для предприятия.
type Miner interface {
	Run(ctx context.Context) <-chan int
	Info() MinerInfo
	Price() int
}

// 1. Создаем структуру шартера с полями (в них будет информация о том, что и как он делат, ее будем использовать для внутренней части программы)
type MinerFirst struct {
	id                  string
	class               string
	prise               int
	energe              int
	costMiner           int //количество угля, которое шахтер может добыть за одну добычу
	interval            time.Duration
	bonusUseStrongMiner int //бонус, который моет быть у шахтера только 3го класса
	allMined            int //количество угля, которое шахтер добыл за всю жизнь
	doneCh              chan<- string
}

// 2. Делаем структуру шахтера с отдельными данными. которые будут отправляться клиенту через JSON по Http
// Также пишем json-тег структуры, т к будем работать с пользователем
type MinerInfo struct {
	ID     string `json:"id"`
	Class  string `json:"class"`
	Energy int    `json:"energy"` //Количесвто энергии, которое осталось у активного шахтера
	Mined  int    `json:"mined"`  //Весь добытый уголь
	IsUP   bool   `json:"isUp"`   //Активный или уже отработанный
}

// 3. Делаем конструктор, который будет принимать только класс шахтера, чтобы при объявлении переменной у нас для каждого класса уже
// были подготовлены все поля с готовыми значениями
// Miner передаем по указателю, т к Miner - живой объект и его данные должны изменяться в реальном времени. Поэтому *Miner
// Делаем валидацию на класс Шахтера, чтобы строка не была пустой
func NewMiner(class string, doneCH chan<- string) (*MinerFirst, error) {
	if class == "" {
		return nil, errors.New("Ошибка, класс шахтера не может быть пустым")
		//Два значения возвращаем, при ошибке Шахтер - nil, и саму ошибку
	}

	m := &MinerFirst{}

	//Делаем валидацию на проверку класса шахтера, чтобы пользователь не путал название
	switch class {
	case "small":
		m.class = "small"
		m.prise = 5
		m.energe = 30
		m.costMiner = 1
		m.interval = 3 * time.Second
		m.bonusUseStrongMiner = 0
	case "normal":
		m.class = "normal"
		m.prise = 50
		m.energe = 45
		m.costMiner = 3
		m.interval = 2 * time.Second
		m.bonusUseStrongMiner = 0
	case "strong":
		m.class = "strong"
		m.prise = 450
		m.energe = 60
		m.costMiner = 10
		m.interval = 1 * time.Second
		m.bonusUseStrongMiner = 3
	default:
		return nil, errors.New("неизвестный класс шахтера: " + class)
	}

	// Генерация ID
	m.id = generateID() // функция, которую ты напишешь

	return m, nil
}

func generateID() string {
	return rand.Text()

}

// 4. Создаем метод, в котором шартеры будут добывать уголь
func (m *MinerFirst) Run(ctx context.Context) <-chan int {
    ch := make(chan int)

    go func() {
        defer close(ch)

        for {
            select {
            case <-ctx.Done():
                // Отправляем ID при отмене контекста
                select {
                case m.doneCh <- m.id:
                default:
                }
                return

            default:
                if m.energe <= 0 {
                    // Отправляем ID при окончании энергии
                    select {
                    case m.doneCh <- m.id:
                    default:
                    }
                    return
                }

                myCost := m.costMiner
                time.Sleep(m.interval)
                ch <- myCost
                m.allMined += myCost
                m.energe--

                if m.bonusUseStrongMiner > 0 {
                    m.costMiner += m.bonusUseStrongMiner
                }
            }
        }
    }()

    return ch
}

// 5. Создаем метод с информацией о шахтере, которую будем передавать клиенту.
func (m *MinerFirst) Info() MinerInfo {
	return MinerInfo{
		ID:     m.id,
		Class:  m.class,
		Energy: m.energe,
		Mined:  m.allMined,
		IsUP:   m.energe > 0,
	}
}

func (m *MinerFirst) Price() int {
	return m.prise
}
