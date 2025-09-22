package models

type Post struct {
	ID        int    `json:"id"`
	Author_id int    `json:"author_id"`
	Title     string `json:"title"`
}
