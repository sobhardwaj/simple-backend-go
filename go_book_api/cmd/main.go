package main

import (
	"go_book_api/api"

	"github.com/gin-gonic/gin"
)

func mainLocal() {
	api.InitLocalDB()
	r := gin.Default()
	//routes
	r.POST("/book", api.CreateBook)
	r.GET("/books", api.GetBooks)
	r.GET("/book/:id", api.GetBook)
	r.PUT("/book/:id", api.UpdateBook)
	r.DELETE("/book/:id", api.DeleteBook)
	r.Run(":8080")
}
func mainPord() {
	api.InitProdDB()
	r := gin.Default()
	//routes
	r.POST("/book", api.CreateBook)
	r.GET("/books", api.GetBooks)
	r.GET("/book/:id", api.GetBook)
	r.PUT("/book/:id", api.UpdateBook)
	r.DELETE("/book/:id", api.DeleteBook)
	r.Run(":8080")
}
