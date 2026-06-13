package main

import (
    "net/http"
    "github.com/gin-gonic/gin"
)

func main() {
    r := gin.Default()

    r.GET("/", func(c *gin.Context) {
        c.String(http.StatusOK, "Hello Vaibhav Vishal")
    })

    r.GET("/albums", func(c *gin.Context) {
        albums := []gin.H{
            {"id": "1", "title": "Blue Train", "artist": "John Coltrane", "price": 56.99},
            {"id": "2", "title": "Jeru", "artist": "Gerry Mulligan", "price": 17.99},
            {"id": "3", "title": "Sarah Vaughan and Clifford Brown", "artist": "Sarah Vaughan", "price": 39.99},
        }
        c.IndentedJSON(http.StatusOK, albums)
    })

    r.Run(":8080")
}