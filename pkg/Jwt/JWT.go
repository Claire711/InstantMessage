package Jwt

import (
	"NeauIM/conf"
	log "NeauIM/pkg/log"
	"errors"
	"fmt"

	"time"

	"github.com/dgrijalva/jwt-go"
	"github.com/gin-gonic/gin"
)

var instance = &JWTMiddleware{}

// JWTClaims 自定义JWT声明
type JWTClaims struct {
	UserID uint64 `json:"user_id"`
	Email  string `json:"email"`
	jwt.StandardClaims
}
type JwtConfig struct {
	SecretKey         string        `yaml:"secretKey"`
	TokenExpire       time.Duration `yaml:"tokenExpire"`
	RefreshExpire     time.Duration `yaml:"refreshExpire"`
	TokenHeaderKey    string        `yaml:"tokenHeaderKey"`
	RefreshTokenKey   string        `yaml:"refreshTokenKey"`
	NewAccessTokenKey string        `yaml:"newAccessTokenKey"`
	SkipPaths         []string      `yaml:"skipPaths"`
	SkipPathsMap      map[string]bool
}

// JWTMiddleware JWT中间件
type JWTMiddleware struct {
	config *JwtConfig
}

// InitJwtConf jwt初始化
func InitJwtConf(conf *conf.JwtConfig) {
	instance.config = &JwtConfig{
		SecretKey:         conf.SecretKey,
		TokenExpire:       conf.TokenExpire,
		RefreshExpire:     conf.RefreshExpire,
		TokenHeaderKey:    conf.TokenHeaderKey,
		RefreshTokenKey:   conf.RefreshTokenKey,
		NewAccessTokenKey: conf.NewAccessTokenKey,
		SkipPaths:         conf.SkipPaths,
	}
	instance.config.SkipPathsMap = make(map[string]bool)
	for _, path := range conf.SkipPaths {
		instance.config.SkipPathsMap[path] = true
	}
}

// NewJWTMiddleware 创建JWT中间件实例
func NewJWTMiddleware() *JWTMiddleware {
	return instance
}

// Authenticate 验证JWT令牌中间件
func (m *JWTMiddleware) Authenticate() gin.HandlerFunc {

	return func(c *gin.Context) {
		// 检查路径是否需要跳过 JWT
		if instance.config.SkipPathsMap[c.Request.URL.Path] {
			c.Next() // 跳过 JWT 验证
			return
		}
		// 从请求头中获取令牌
		authHeader := c.GetHeader(instance.config.TokenHeaderKey)
		if authHeader == "" {
			log.Sugar.Error(" 缺少认证信息")
			c.AbortWithStatusJSON(401, gin.H{
				"code":    401,
				"message": "缺少认证信息",
			})
			return
		}

		// 提取令牌
		tokenStr := authHeader

		// 解析令牌
		claims, isTokenExpired, err := m.ParseToken(tokenStr)
		if err != nil {
			if isTokenExpired {
				// 从请求头获取刷新令牌
				refreshTokenStr := c.GetHeader(instance.config.RefreshTokenKey)
				if refreshTokenStr == "" {
					log.Sugar.Error("缺少刷新令牌")
					c.AbortWithStatusJSON(401, gin.H{
						"code":    401,
						"message": "缺少刷新令牌",
					})
					return
				}
				// 生成新的访问令牌
				newTokenStr, err := m.RefreshToken(refreshTokenStr)
				if err != nil {
					log.Sugar.Error("刷新令牌失败")
					c.AbortWithStatusJSON(401, gin.H{
						"code":    401,
						"message": "刷新令牌失败：" + err.Error(),
					})
					return
				}

				// 设置新的访问令牌到响应头
				c.Header(instance.config.NewAccessTokenKey, newTokenStr)

				// 解析新的访问令牌并获取用户信息
				claims, _, err = m.ParseToken(newTokenStr)
				if err != nil {
					log.Sugar.Error("刷新令牌无效")
					c.AbortWithStatusJSON(401, gin.H{
						"code":    401,
						"message": "刷新后令牌无效",
					})
					return
				}
			} else {
				log.Sugar.Error(err)
				c.AbortWithStatusJSON(401, gin.H{
					"code":    401,
					"message": err.Error(),
				})
				return
			}
		}
		// 将用户信息存入上下文
		c.Set("user_id", claims.UserID)

		c.Next()
	}
}

// GenerateToken 生成JWT令牌
func (m *JWTMiddleware) GenerateToken(userID uint64, email string) (string, string, error) {
	// 创建标准声明
	claims := JWTClaims{
		UserID: userID, 
		Email:  email,
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: time.Now().Add(instance.config.TokenExpire).Unix(),
			Issuer:    "neauim",
		},
	}

	// 创建刷新令牌声明
	refreshClaims := JWTClaims{
		UserID: userID,
		Email:  email,
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: time.Now().Add(instance.config.RefreshExpire).Unix(),
			Issuer:    "neauim",
		},
	}

	// 生成令牌
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenStr, err := token.SignedString([]byte(instance.config.SecretKey))
	if err != nil {
		log.Sugar.Error("生成令牌失败: %v", err)
		return "", "", fmt.Errorf("生成令牌失败: %v", err)
	}

	// 生成刷新令牌
	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	refreshTokenStr, err := refreshToken.SignedString([]byte(instance.config.SecretKey))
	if err != nil {
		log.Sugar.Error("生成刷新令牌失败: %v", err)
		return "", "", fmt.Errorf("生成刷新令牌失败: %v", err)
	}

	return tokenStr, refreshTokenStr, nil
}

// RefreshToken 刷新JWT令牌
func (m *JWTMiddleware) RefreshToken(refreshTokenStr string) (string, error) {
	// 解析刷新令牌
	claims, _, err := m.ParseToken(refreshTokenStr)
	if err != nil {
		return "", err
	}

	// 生成新的访问令牌
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, JWTClaims{
		UserID: claims.UserID,
		Email:  claims.Email,

		StandardClaims: jwt.StandardClaims{
			ExpiresAt: time.Now().Add(instance.config.TokenExpire).Unix(),
			Issuer:    "neauim",
		},
	})

	return token.SignedString([]byte(instance.config.SecretKey))
}

// ParseToken 解析JWT令牌 bool返回值是判断token是否过期， 请勿滥用
func (m *JWTMiddleware) ParseToken(tokenStr string) (*JWTClaims, bool, error) {
	// 解析令牌
	token, err := jwt.ParseWithClaims(tokenStr, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		// 验证签名方法
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("无效的签名方法: %v", token.Header["alg"])
		}
		return []byte(instance.config.SecretKey), nil
	})

	if err != nil {
		// 处理常见错误
		var ve *jwt.ValidationError
		if errors.As(err, &ve) {
			if ve.Errors&jwt.ValidationErrorExpired != 0 {
				return nil, true, errors.New("令牌已过期")
			} else if ve.Errors&jwt.ValidationErrorSignatureInvalid != 0 {
				return nil, false, errors.New("无效的签名")
			}
		}
		log.Sugar.Error("解析令牌失败: %v", err)
		return nil, false, errors.New("解析令牌失败！")
	}

	// 验证令牌
	if claims, ok := token.Claims.(*JWTClaims); ok && token.Valid {
		return claims, false, nil
	}

	return nil, false, errors.New("无效的令牌")
}
