package main

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type post struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Contents string `json:"contents"`
	Created  string `json:"created"`
}

var posts = []post{
	{ID: "1", Title: "Post 1", Contents: "Post 1", Created: time.Now().Format("2006-01-02 15:04:05")},
	{ID: "1", Title: "Post 2", Contents: "Post 2", Created: time.Now().Format("2006-01-02 15:04:05")},
	{ID: "1", Title: "Post 3", Contents: "Post 3", Created: time.Now().Format("2006-01-02 15:04:05")},
}

func getPosts(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, posts)
}

func main() {
	router := gin.Default()
	router.GET("/posts", getPosts)

	err := router.Run(":8080")
	if err != nil {
		return
	}
}
