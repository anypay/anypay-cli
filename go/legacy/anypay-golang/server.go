package main

import (
	_ "database/sql"
	"github.com/gin-gonic/gin"
	"github.com/jinzhu/gorm"
	_ "github.com/jinzhu/gorm/dialects/postgres"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"log"
	"net/http"
	"os"
  "github.com/anypay/anypay-golang/longlived"
)

type Invoice struct {
	gorm.Model
	Id  uint   `json:"id" gorm:"primary_key"`
	Uid string `json:"uid"`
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

			c.JSON(http.StatusOK, gin.H{"invoice": invoice})

		}

	})

	r.POST("/long_lived_invoices", func(c *gin.Context) {

    params := longlived.LongLivedInvoiceParams{
      Currency: "USD",
      Amount: 6740.51,
    }

    invoice := longlived.CreateLongLivedInvoice(params)

    c.JSON(http.StatusOK, gin.H{"long_lived_invoice": invoice})

	})

	r.Run(":" + os.Getenv("PORT")) // listen and serve on 0.0.0.0:8080 (for windows "localhost:8080")

}
