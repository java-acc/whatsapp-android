// Author: Ken <kan.zhang-cn@hotmail.com>

package register

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
)

type IOSEnvBase struct {
	Env
	// app签名
	TOKEN string
	// whatsapp 版本号
	VERSION string
	// 设备类型
	OSNAME string
	// 设备版本
	OSVERSION string
	// 制造商
	MANUFACTURER string
	// 设备名
	DEVICENAME string

	BUILDVERSION string
}

func (s *AndroidEnvBase) GetiosToken(phoneNumber string) string {
	hashArray := md5.Sum([]byte(s.VERSION))
	Token := fmt.Sprintf("0a1mLfGUIBVrMKF1RdvLI5lkRBvof6vn0fD2QRSM%s", hex.EncodeToString(hashArray[:]))
	//fmt.Println(Token)
	/*data := []byte(fmt.Sprintf(Token, phoneNumber))
	return fmt.Sprintf("%x", md5.Sum(data))*/
	combinedData := Token + phoneNumber
	hashArrays := md5.Sum([]byte(combinedData))
	return hex.EncodeToString(hashArrays[:])
}

func (s *AndroidEnvBase) WAIOSUserAgent() string {
	//WhatsApp/2.23.13.82 iOS/15.3.1 Device/iPhone_7
	return fmt.Sprintf("WhatsApp/%s %s/%s Device/%s", s.VERSION, s.OSNAME, s.OSVERSION, s.DEVICENAME)
}
