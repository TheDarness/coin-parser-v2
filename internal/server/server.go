package server

import (
	"fmt"
	"net/http"
	"strconv"

	"crypto-rate-bot/internal/api"

	"github.com/gin-gonic/gin"
)

type Server struct {
	CoinAPIKey string
}

func (s *Server) Start(port string) error {
	r := gin.Default()

	r.Static("/static", "./static")

	r.LoadHTMLGlob("templates/*.html")

	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", nil)
	})

	r.POST("/rate", s.handleWebRate)

	apiGroup := r.Group("/api")
	{
		apiGroup.GET("/rate", s.handleRate)
		apiGroup.GET("/stats", s.handleStats)
	}

	return r.Run(":" + port)
}

func (s *Server) handleWebRate(c *gin.Context) {
	base := c.PostForm("base")
	quote := c.PostForm("quote")
	amountStr := c.PostForm("amount")

	amount, err := strconv.ParseFloat(amountStr, 64)
	if err != nil {
		amount = 1.0
	}

	rate, err := api.GetCryptoRate(s.CoinAPIKey, base, quote)
	if err != nil {
		c.HTML(http.StatusOK, "index.html", gin.H{
			"show_result": true,
			"error":       err.Error(),
		})
		return
	}

	finalRate := *rate.Rate * amount
	formattedRate := fmt.Sprintf("%.4f", finalRate)

	c.HTML(http.StatusOK, "index.html", gin.H{
		"show_result": true,
		"base":        *rate.AssetIDBase,
		"quote":       *rate.AssetIDQuote,
		"amount":      amount,
		"final_rate":  formattedRate,
	})
}

func (s *Server) handleRate(c *gin.Context) {
	base := c.Query("base")
	quote := c.Query("quote")
	amountStr := c.DefaultQuery("amount", "1")

	if base == "" || quote == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Missing params"})
		return
	}

	amount, _ := strconv.ParseFloat(amountStr, 64)

	rate, err := api.GetCryptoRate(s.CoinAPIKey, base, quote)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"base":       *rate.AssetIDBase,
		"quote":      *rate.AssetIDQuote,
		"amount":     amount,
		"final_rate": *rate.Rate * amount,
	})
}

func (s *Server) handleStats(c *gin.Context) {
	symbol := c.Query("symbol")
	fiat := c.DefaultQuery("fiat", "UAH")

	if symbol == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Symbol required"})
		return
	}

	stats, err := api.GetCoinStats(s.CoinAPIKey, symbol, fiat)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, stats)
}
