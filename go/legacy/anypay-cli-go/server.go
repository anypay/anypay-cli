package main

import (
  "fmt"
  "github.com/gin-gonic/gin"
  "net/http"
  "github.com/joho/godotenv"
  "github.com/jinzhu/gorm"
  "log"
  "os"
  _ "database/sql"
  _ "github.com/lib/pq"
  _ "github.com/jinzhu/gorm/dialects/postgres"
)

type Invoice struct {
  gorm.Model
  Id     uint   `json:"id" gorm:"primary_key"`
  Uid    string   `json:"uid"`
}

func main() {

  err := godotenv.Load()

  if err != nil {
    log.Fatal("error loading .env file")
  }

  db, err := gorm.Open("postgres", os.Getenv("DATABASE_URL"))

  if err != nil {
      log.Fatal(err)
  }

  r := gin.Default()

  r.GET("/invoices/:uid", func(c *gin.Context) {

    var invoice Invoice

    db.Where("uid = ?", c.Param("uid")).First(&invoice)

   if invoice.Id == 0 {

     c.JSON(http.StatusNotFound, gin.H{"error": "invoice not found"})

   } else {

		 c.JSON(http.StatusOK, gin.H{ "invoice": invoice})

   }

	})

  r.Run(":" + os.Getenv("PORT")) // listen and serve on 0.0.0.0:8080 (for windows "localhost:8080")

  fmt.Println("gin server running on port 8080")

}
