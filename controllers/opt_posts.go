package controllers

import (
	"net/http"

	"github.com/esphere-tech/n_plus_one_problem/db"
	"github.com/gin-gonic/gin"
)

func GetAuthorsAndPostsOptimized(ctx *gin.Context) {
	type AuthorWithPosts struct {
		AuthorID int    `db:"author_id" json:"author_id"`
		Name     string `db:"name" json:"name"`
		PostID   int    `db:"post_id" json:"post_id"`
		Title    string `db:"title" json:"title"`
	}

	var results []AuthorWithPosts
	query := `
        SELECT a.id as author_id, a.name, p.id as post_id, p.title
        FROM authors a
        LEFT JOIN posts p ON p.author_id = a.id
    `

	if err := db.DB.Select(&results, query); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to fetch data",
			"error": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, results)
}
