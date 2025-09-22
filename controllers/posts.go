package controllers

import (
	"net/http"
	// "database/sql"
	"github.com/gin-gonic/gin"

	"github.com/esphere-tech/n_plus_one_problem/db"
	"github.com/esphere-tech/n_plus_one_problem/models"
)

func GetAuthorsAndPosts(ctx *gin.Context) {
	// fetching all the authors
	var authors []models.Author
	query := "SELECT * FROM authors"
	if err := db.DB.Select(&authors, query); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Error fetching the authors",
		})
		return
	}

	for i, author := range authors {
		var posts []models.Post
		query = "SELECT * FROM posts WHERE author_id = $1"
		if err := db.DB.Select(&posts, query, author.ID); err == nil {
			authors[i].Posts = posts
		}
	}

	ctx.JSON(http.StatusOK, authors)
}
