package middleware

import (
	"fmt"
	"net/http"
	"runtime/debug"

	"github.com/fsj00/smart-english-tutor/internal/api"
	"github.com/gin-gonic/gin"
)

// Recovery 恢复中间件
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				// 打印错误堆栈
				fmt.Printf("[PANIC] %v\n%s\n", err, debug.Stack())

				// 返回500错误
				api.InternalServerError(c, "internal server error")
				c.Abort()
			}
		}()

		c.Next()
	}
}

// RecoveryWithWriter 带自定义输出的恢复中间件
func RecoveryWithWriter(out func(string, ...interface{})) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				// 输出错误信息
				stack := debug.Stack()
				out("[PANIC] %v\n%s", err, stack)

				// 返回500错误
				c.JSON(http.StatusInternalServerError, gin.H{
					"code":    500,
					"message": "internal server error",
				})
				c.Abort()
			}
		}()

		c.Next()
	}
}

// CustomRecovery 自定义恢复中间件
func CustomRecovery(handle func(c *gin.Context, err interface{})) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				handle(c, err)
			}
		}()

		c.Next()
	}
}
