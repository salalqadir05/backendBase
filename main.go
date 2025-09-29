package main

import "github.com/gin-gonic/gin"

func main() {
  router := gin.Default()
  router.GET("/ping", func(c *gin.Context) {
    c.JSON(200, gin.H{
      "message": "baseBackend is Up on the port http://0.0.0.0:8080/ping",
    })
  })
  router.Run()
}