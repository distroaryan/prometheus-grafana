package main

import (
	"net/http"

	"github.com/distroaryan/prometheus-grafana/middleware"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	internalServerError = "Internal Server Error"
	notFound            = "Not Found"
)

func main() {
	r := gin.Default()

	middleware.PrometheusInit()

	// Prometheus metrics endpoint
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))

	// Middleware to track request metrics
	r.Use(middleware.TrackMetrics())

	// A simple route to increment request count
	r.GET("/", func(c *gin.Context) {
		c.String(http.StatusOK, "Hello Prometheus")
	})

	r.GET("/get-user", func(c *gin.Context) {
		// get the value for query parameter "param" with the empty default value
		param := c.DefaultQuery("param", "")

		if param == "error" {
			c.JSON(http.StatusInternalServerError, gin.H{
				"message": internalServerError,
			})
			return 
		}

		if param == "not-found" {
			c.JSON(http.StatusNotFound, gin.H{
				"message": notFound,
			})
			return 
		}

		c.String(http.StatusOK, "Success Get user")
	})

	r.GET("/get-role", func(c *gin.Context) {
		param := c.DefaultQuery("param", "")

		if param == "error" {
			c.JSON(http.StatusInternalServerError, gin.H{
				"message": internalServerError,
			})
			return 
		}

		if param == "not-found" {
			c.JSON(http.StatusNotFound, gin.H{
				"message": notFound,
			})
			return 
		}
		c.String(http.StatusOK, "Success Get roles")
	})

		r.GET("/get-level", func(c *gin.Context) {
		param := c.DefaultQuery("param", "")

		if param == "error" {
			c.JSON(http.StatusInternalServerError, gin.H{
				"message": internalServerError,
			})
			return 
		}

		if param == "not-found" {
			c.JSON(http.StatusNotFound, gin.H{
				"message": notFound,
			})
			return 
		}
		c.String(http.StatusOK, "Success Get levels")
	})

	// start the gin server
	r.Run("127.0.0.1:8080")
}
