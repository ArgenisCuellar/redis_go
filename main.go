package main

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
)

func requiredHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		authorizationHeader := c.GetHeader("Authorization")
		if authorizationHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
			return
		}
		c.Next()
	}
}
func main() {

	router := gin.Default()
	featureFlag := router.Group("/feature-flag", requiredHeaders())
	featureFlag.GET("/:key", getFeatureFlag)
	featureFlag.POST("", setFeatureFlag)

	err := router.Run("localhost:8080")
	if err != nil {
		return
	}
}

func getFeatureFlag(c *gin.Context) {
	key := c.Param("key")

	client := getRedisClient()
	ctx := context.Background()
	val, err := client.Get(ctx, key).Result()

	if err != nil {
		c.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "error getting feature flag", "error": err.Error()})
		return
	}

	c.IndentedJSON(http.StatusOK, gin.H{"value": val})
}

func setFeatureFlag(c *gin.Context) {
	var newFeatureFlag featureFlag
	if err := c.BindJSON(&newFeatureFlag); err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON"})
		return
	}

	client := getRedisClient()
	ctx := context.Background()

	err := client.Set(ctx, newFeatureFlag.Key, newFeatureFlag.Value, 0).Err()
	if err != nil {
		c.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "error setting up feature flag", "error": err.Error()})
		return
	}

	c.IndentedJSON(http.StatusCreated, gin.H{"key": newFeatureFlag.Key, "value": newFeatureFlag.Value})
}
