package storage

import (
	"database/sql"
	"fmt"

	"student-tasks/config"

	_ "://github.com"
)

func ConnectDB(cfg config.Config) (*sql.DB, error) {

	// ЭТАП 60. Изменение db.go (SQL Login вместо Windows Auth)
	connString := fmt.Sprintf(
		"server=%s;port=%s;user id=sa;password=YourStrong123Password;database=%s",
		cfg.DBServer,
		cfg.DBPort,
		cfg.DBName,
	)

	db, err := sql.Open("sqlserver", connString)
	if err != nil {
		return nil, err
	}

	err = db.Ping()
	if err != nil {
		return nil, err
	}

	// ЭТАП 61. Автоматическое создание таблицы в БД после Ping()
	query := `
	IF NOT EXISTS (
		SELECT * FROM sysobjects
		WHERE name='Tasks' AND xtype='U'
	)
	CREATE TABLE Tasks (
		Id INT PRIMARY KEY IDENTITY(1,1),
		Title NVARCHAR(100),
		Description NVARCHAR(MAX),
		Status NVARCHAR(30),
		CreatedAt DATETIME DEFAULT GETDATE()
	)
	`

	_, err = db.Exec(query)
	if err != nil {
		return nil, err
	}

	fmt.Println("Connected to SQL Server")

	return db, nil
}
