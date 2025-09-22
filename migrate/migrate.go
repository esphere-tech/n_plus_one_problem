package main

import "github.com/esphere-tech/n_plus_one_problem/db"

func main() {
	if err := db.ConnectDB(); err != nil {
		panic("Error connecting to the mysql db")
	}

	// create tables
	author := `
	CREATE TABLE IF NOT EXISTS authors (
		id INT PRIMARY KEY AUTO_INCREMENT,
		name VARCHAR(100) NOT NULL
	);`

	post := `
	CREATE TABLE IF NOT EXISTS posts (
		id INT PRIMARY KEY AUTO_INCREMENT,
		author_id INT NOT NULL,
		title VARCHAR(300) NOT NULL,
		FOREIGN KEY (author_id) REFERENCES authors (id)
	);`

	tables := []string{author, post}
	for _, table := range tables {
		if _, err := db.DB.Exec(table); err != nil {
			panic(err)
		}
	}
}
