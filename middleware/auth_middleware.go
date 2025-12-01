package middleware

import (
	"TASK/data"
	"fmt"
	"strings"

	"github.com/dgrijalva/jwt-go"
	"github.com/gin-gonic/gin"
)

func UserAuthMiddleWare() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		auth_header := ctx.GetHeader("Authorization")
		if auth_header == "" {
			ctx.IndentedJSON(401, gin.H{
				"message": "Authorization header required",
			})
			ctx.Abort()
			return
		}
		headerPart := strings.Split(auth_header, " ")
		if len(headerPart) != 2 || strings.ToLower(headerPart[0]) != "bearer" {
			ctx.IndentedJSON(401, gin.H{
				"error": "invalid authorization header",
			})
			ctx.Abort()
			return
		}
		token, err := jwt.Parse(headerPart[1], func(t *jwt.Token) (interface{}, error) {
			_, ok := t.Method.(*jwt.SigningMethodHMAC)
			if !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
			}
			return data.Secret, nil
		})
		if err != nil || !token.Valid {
			ctx.JSON(401, gin.H{"error": "Invalid JWT"})
			ctx.Abort()
			return
		}
		ctx.Next()
	}

}

func AdminAuthMiddleWare() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		auth_header := ctx.GetHeader("Authorization")
		if auth_header == "" {
			ctx.IndentedJSON(401, gin.H{
				"message": "Authorization header required",
			})
			ctx.Abort()
			return
		}
		headerPart := strings.Split(auth_header, " ")
		if len(headerPart) != 2 || strings.ToLower(headerPart[0]) != "bearer" {
			ctx.IndentedJSON(401, gin.H{
				"error": "invalid authorization header",
			})
			ctx.Abort()
			return
		}
		token, err := jwt.Parse(headerPart[1], func(t *jwt.Token) (interface{}, error) {
			_, ok := t.Method.(*jwt.SigningMethodHMAC)
			if !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
			}
			return data.Secret, nil
		})
		if err != nil || !token.Valid {
			ctx.JSON(401, gin.H{"error": "Invalid JWT"})
			ctx.Abort()
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			ctx.JSON(401, gin.H{"error": "Invalid token claims"})
			ctx.Abort()
			return
		}

		isadmin, ok := claims["isAdmin"].(bool)
		if !ok || !isadmin {
			ctx.JSON(403, gin.H{"error": "Admin access required"}) // 403 Forbidden
			ctx.Abort()
			return
		}
		ctx.Next()
	}

}
