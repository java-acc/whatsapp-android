// Author: Ken <kan.zhang-cn@hotmail.com>

package register

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"errors"
	"fmt"
)

// 环境
type Env interface {
	GetToken(phone string) string
	GetiosToken(phone string) string
	WAIOSUserAgent() string
	WAUserAgent() string
	DeviceName() string
}

func TestToken(phone, key, dexMd5, sig string) (string, error) {
	return androidCalcWAToken(phone, key, dexMd5, sig)
}

func androidCalcWAToken(phone, key, dexMd5, sig string) (string, error) {
	var sourceData string
	var err error
	if len(phone) == 0 || len(key) == 0 || len(dexMd5) == 0 || len(sig) == 0 {
		// 缺少重要参数计算token失败
		return "", errors.New("Failed to calculate token due to missing important parameters")
	}
	// key
	_key, err := base64.StdEncoding.DecodeString(key)
	if err != nil {
		sourceData = key
		err = fmt.Errorf("Base64 decode failure source %s", sourceData)
		return "", err
	}
	// _md5
	_dexMd5, err := base64.StdEncoding.DecodeString(dexMd5)
	if err != nil {
		sourceData = dexMd5
		err = fmt.Errorf("Base64 decode failure source %s", sourceData)
		return "", err
	}
	// _sig
	_sig, err := base64.StdEncoding.DecodeString(sig)
	if err != nil {
		sourceData = sig
		err = fmt.Errorf("Base64 decode failure source %s", sourceData)
		return "", err
	}

	h := hmac.New(sha1.New, _key[:64])
	h.Write(_sig)
	h.Write(_dexMd5)
	h.Write([]byte(phone))
	return base64.StdEncoding.EncodeToString(h.Sum(nil)), nil
}

func getToken(phone, key, dexMd5, sig string) (string, error) {
	keyDecoded, _ := base64.StdEncoding.DecodeString(key)
	sigDecoded, _ := base64.StdEncoding.DecodeString(sig)
	clsDecoded, _ := base64.StdEncoding.DecodeString(dexMd5)
	data := append(sigDecoded, append(clsDecoded, []byte(phone)...)...)

	opad := make([]byte, 64)
	ipad := make([]byte, 64)
	for i := 0; i < 64; i++ {
		opad[i] = 0x5C ^ keyDecoded[i]
		ipad[i] = 0x36 ^ keyDecoded[i]
	}
	hash := hmac.New(sha1.New, keyDecoded)
	subHash := hmac.New(sha1.New, ipad)
	subHash.Write(data)
	hash.Write(opad)
	hash.Write(subHash.Sum(nil))
	result := base64.StdEncoding.EncodeToString(hash.Sum(nil))
	return result, nil
}

func generateRequestToken(phone, key, dexMd5, sig string) (string, error) {
	key2, _ := base64.StdEncoding.DecodeString("/UIGKU1FVQa+ATM2A0za7G2KI9S/CwPYjgAbc67v7ep42eO/WeTLx1lb1cHwxpsEgF4+PmYpLd2YpGUdX/A2JQitsHzDwgcdBpUf7psX1BU=")
	data := []byte(sig + dexMd5 + phone)

	opad := make([]byte, 64)
	ipad := make([]byte, 64)
	for i := 0; i < 64; i++ {
		opad[i] = 0x5C ^ key2[i]
		ipad[i] = 0x36 ^ key2[i]
	}

	ipadHash := hmac.New(sha1.New, key2)
	ipadHash.Write(ipad)
	ipadHash.Write(data)
	ipadHashResult := ipadHash.Sum(nil)

	output := hmac.New(sha1.New, key2)
	output.Write(opad)
	output.Write(ipadHashResult)

	return base64.StdEncoding.EncodeToString(output.Sum(nil)), nil
}
