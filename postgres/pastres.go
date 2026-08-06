package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)
//Создание подключения
func CheckConnectionh() {
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, "postgres://postgres:652121@localhost:5432/postgres?sslmode=disable")

	if err != nil {
		panic(err)
	}
	if err := conn.Ping(ctx); err != nil {
		panic(err)
	}
	fmt.Println("Подключение к базе дынных произошло успешно!")
}
