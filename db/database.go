package db

import (
	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
)

var DB *sqlx.DB

func ConnectDB() error {
	var err error
	DB, err = sqlx.Open("mysql", "root:walter8236@/nplusone")
	if err != nil {
		return err
	}

	return nil
}
