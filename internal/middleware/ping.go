package middleware

import (
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
)

func Ping(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := db.Ping(); err != nil {
			c.AbortWithError(http.StatusInternalServerError, err)
			return
		}

		c.Next()
	}
}
