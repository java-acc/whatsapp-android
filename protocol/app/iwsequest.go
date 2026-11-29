// Author: Ken <kan.zhang-cn@hotmail.com>

package app

//IWSRequest 检查是否有 未上传的identity key
type IWSRequest interface {
	GetWapp() *WaApp
}
