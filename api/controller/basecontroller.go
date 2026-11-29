// Author: Ken <kan.zhang-cn@hotmail.com>

package controller

import (
	"fmt"
	"net/http"
	"ws-go/api/vo"

	"github.com/gin-gonic/gin"
)

// 验证并判断,是否在线
func validateData(ctx *gin.Context, model interface{}) bool {
	err := ctx.ShouldBindJSON(&model)
	if err != nil {
		fmt.Println(err.Error())
		ctx.JSON(http.StatusOK, vo.SubmitDataError())
		ctx.Abort()
		return false
	}
	return true
}
