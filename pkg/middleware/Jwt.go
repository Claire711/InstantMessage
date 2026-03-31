package middleware

import (
	Jwt "NeauIM/pkg/Jwt"
	"github.com/gin-gonic/gin"
)

func JWT() gin.HandlerFunc {

	return Jwt.NewJWTMiddleware().Authenticate()

}
