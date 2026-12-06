package db

import (
	"database/sql"
	"errors"
	"fmt"
	"os"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

const schema = `
CREATE TABLE scheduler (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	date CHAR(8) NOT NULL DEFAULT "",
	title VARCHAR(1000) NOT NULL DEFAULT "",
	comment TEXT NOT NULL DEFAULT "",
	repeat VARCHAR(128) NOT NULL DEFAULT ""
);

CREATE INDEX idx_scheduler_date ON scheduler(date);
`

func Init(dbFile string) error {
	// Проверяем, существует ли файл базы данных.
	_, err := os.Stat(dbFile)

	install := false

	if errors.Is(err, os.ErrNotExist) {
		install = true
	} else if err != nil {
		return fmt.Errorf("ошибка проверки файла БД: %w", err)
	}

	// Открываем базу данных.
	DB, err = sql.Open("sqlite", dbFile)
	if err != nil {
		return fmt.Errorf("ошибка открытия БД: %w", err)
	}

	// Проверяем соединение.
	if err := DB.Ping(); err != nil {
		DB.Close()
		return fmt.Errorf("ошибка подключения к БД: %w", err)
	}

	// Если файла не было, создаём таблицу и индекс.
	if install {
		if _, err := DB.Exec(schema); err != nil {
			DB.Close()
			return fmt.Errorf("ошибка создания структуры БД: %w", err)
		}
	}

	return nil
}
