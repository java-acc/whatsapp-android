// Author: Ken <kan.zhang-cn@hotmail.com>

package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"strconv"
	"time"
	"ws-go/api/dto"
	"ws-go/api/vo"
	"ws-go/protocol/db"
	"ws-go/protocol/register"
)

// SendRegisterSmsService 发送注册验证码
func SendRegisterSmsService(dto dto.SendVerifyCodeDto) vo.Resp {
	if dto.Cc == 0 || dto.Phone == "" {
		return vo.IncompleteParameters()
	}
	r := &register.WaRegistration{
		Lc:    dto.Lc,
		Lg:    dto.Lg,
		WAId:  dto.Phone,
		Proxy: dto.Socks5,
		DeEnv: register.AndroidVersion(dto.Signature, dto.Md5classes, dto.Key, dto.Version, dto.OsName, dto.OsVersion, dto.Manufacturer, dto.DeviceName, dto.BuildVersion),
		// 号码环境及密钥环境
		DeConfig: register.GenerateWAConfig(dto.Mcc, dto.Mnc, dto.SimMcc, dto.SimMnc),
	}
	cc := strconv.Itoa(int(dto.Cc))
	//添加参数
	_, err := r.ExistsRequest(cc, dto.Phone, dto.RegType)
	if err != nil {
		fmt.Println(err.Error())
		return vo.AnErrorOccurred(err)
	}
	key := fmt.Sprintf("whatsapp:sms:%v%v", cc, dto.Phone)
	r.DeConfig = r.DeConfig.SetRegistrationVal()
	_ = db.SETExpirationObj(key, r.DeConfig, 7*24*60*60)

	v := &register.WAConfig{}
	exists, err := db.Exists(key)
	if err != nil {
		fmt.Println(err.Error())
		return vo.AnErrorOccurred(err)
	}
	if exists {
		err := db.GETObj(key, v)
		if err != nil {
			fmt.Println(err.Error())
			return vo.AnErrorOccurred(err)
		}
		r.DeConfig = v
		fmt.Println("cache get is ok")
	} else {
		r.DeConfig = r.DeConfig.SetRegistrationVal()
	}

	Method := register.SMS
	if dto.Method == 1 {
		Method = register.VOICE
	} else if dto.Method == 2 {
		Method = register.CAPTCHA
	}
	resp, err := r.RequestVerifyCode(cc, dto.Phone, Method, dto.RegType)
	if err != nil {
		fmt.Println(err.Error())
		return vo.AnErrorOccurred(err)
	}
	//fmt.Println(resp)
	if dto.Method != 2 {
		if resp.Reason == "code_checkpoint" {
			dto.Method = 2
			return SendRegisterSmsService(dto)
		}
	}

	return vo.Success(resp, "ANDROID", "ok")
}

// SendBusinessRegisterSmsService 发送商业版注册验证码
func SendBusinessRegisterSmsService(dto dto.SendVerifyCodeDto) vo.Resp {
	if dto.Cc == 0 || dto.Phone == "" {
		return vo.IncompleteParameters()
	}
	r := &register.WaRegistration{
		Lc:       dto.Lc,
		Lg:       dto.Lg,
		WAId:     dto.Phone,
		Proxy:    dto.Socks5,
		DeEnv:    register.AndroidBusinessVersion(dto.Signature, dto.Md5classes, dto.Key, dto.Version, dto.OsName, dto.OsVersion, dto.Manufacturer, dto.DeviceName, dto.BuildVersion),
		DeConfig: register.GenerateWAConfig(dto.Mcc, dto.Mnc, dto.SimMcc, dto.SimMnc),
	}
	cc := strconv.Itoa(int(dto.Cc))
	//添加参数
	_, err := r.BusinessExistRequest(cc, dto.Phone, dto.RegType)
	if err != nil {
		fmt.Println(err.Error())
		return vo.AnErrorOccurred(err)
	}
	key := fmt.Sprintf("whatsapp:business-sms:%v%v", cc, dto.Phone)
	r.DeConfig = r.DeConfig.SetRegistrationVal()
	_ = db.SETExpirationObj(key, r.DeConfig, 60*60*24*1)
	v := &register.WAConfig{}
	exists, err := db.Exists(key)
	if err != nil {
		fmt.Println(err.Error())
		return vo.AnErrorOccurred(err)
	}
	if exists {
		err := db.GETObj(key, v)
		if err != nil {
			fmt.Println(err.Error())
			return vo.AnErrorOccurred(err)
		}
		r.DeConfig = v
		fmt.Println("cache get is ok")
	} else {
		r.DeConfig = r.DeConfig.SetRegistrationVal()
	}
	Method := register.SMS
	if dto.Method == 1 {
		Method = register.VOICE
	}
	resp, err := r.RequestVerifyCode(cc, dto.Phone, Method, dto.RegType)
	if err != nil {
		fmt.Println(err.Error())
		return vo.AnErrorOccurred(err)
	}
	if dto.Method != 2 {
		if resp.Reason == "code_checkpoint" {
			dto.Method = 2
			return SendBusinessRegisterSmsService(dto)
		}
	}
	return vo.Success(resp, "PLATFORM_10", "ok")
}

func SendRegisterCaptchaCodeService(dto dto.SendRegisterVerifyDto) vo.Resp {
	if dto.Cc == 0 || dto.Phone == "" || dto.Code == "" {
		return vo.IncompleteParameters()
	}
	r := &register.WaRegistration{
		Lc:    dto.Lc,
		Lg:    dto.Lg,
		WAId:  dto.Phone,
		Proxy: dto.Socks5,
		DeEnv: register.AndroidVersion(dto.Signature, dto.Md5classes, dto.Key, dto.Version, "", "", "", "", ""),
	}
	v := &register.WAConfig{}
	cc := strconv.Itoa(int(dto.Cc))
	key := fmt.Sprintf("whatsapp:sms:%v%v", cc, dto.Phone)
	exists, err := db.Exists(key)
	if err != nil {
		fmt.Println(err.Error())
		return vo.AnErrorOccurred(err)
	}
	if exists {
		err := db.GETObj(key, v)
		if err != nil {
			fmt.Println(err.Error())
			return vo.AnErrorOccurred(err)
		}
		r.DeConfig = v
		fmt.Println("cache get is ok")
	} else {
		r.DeConfig = r.DeConfig.SetRegistrationVal()
	}
	resp, err := r.RequestVerifyCaptchaCode(cc, dto.Phone, dto.Code, dto.RegType)
	if err != nil {
		fmt.Println(err.Error())
		return vo.AnErrorOccurred(err)
	}
	return vo.Success(resp, "CaptchaCode", "ok")
}

// SendRegisterVerify 注册验证
func SendRegisterService(dto dto.SendRegisterVerifyDto) vo.Resp {
	if dto.Cc == 0 || dto.Phone == "" || dto.Code == "" {
		return vo.IncompleteParameters()
	}
	r := &register.WaRegistration{
		Lc:    dto.Lc,
		Lg:    dto.Lg,
		WAId:  dto.Phone,
		Proxy: dto.Socks5,
		DeEnv: register.AndroidVersion(dto.Signature, dto.Md5classes, dto.Key, dto.Version, "", "", "", "", ""),
	}
	v := &register.WAConfig{}
	cc := strconv.Itoa(int(dto.Cc))
	key := fmt.Sprintf("whatsapp:sms:%v%v", cc, dto.Phone)
	exists, err := db.Exists(key)
	if err != nil {
		fmt.Println(err.Error())
		return vo.AnErrorOccurred(err)
	}
	if exists {
		err := db.GETObj(key, v)
		if err != nil {
			fmt.Println(err.Error())
			return vo.AnErrorOccurred(err)
		}
		r.DeConfig = v
		fmt.Println("cache get is ok")
	} else {
		r.DeConfig = r.DeConfig.SetRegistrationVal()
	}
	resp, err := r.FinishRegistration(cc, dto.Phone, dto.Code)
	if err != nil {
		fmt.Println(err.Error())
		return vo.AnErrorOccurred(err)
	}
	if resp.Status == "ok" {
		Pin := GenPin()
		//username, _ := strconv.ParseInt(strconv.Itoa(int(dto.Cc))+dto.Phone, 10, 64)
		//go SetTwoPin(username, r.DeConfig.IdentityPubKey, r.DeConfig.IdentityPriKey, r.DeConfig.StaticPubKey, r.DeConfig.StaticPriKey, dto.Socks5, 0, Pin)
		return vo.Success(r.DeConfig.GenConfigJson(resp.EdgeRoutingInfo, strconv.Itoa(Pin)), "ANDROID", "ok")
	}
	return vo.Success(resp, "ANDROID", "ok")
}

// SendBusinessRegisterService 商业版注册验证
func SendBusinessRegisterService(dto dto.SendRegisterVerifyDto) vo.Resp {
	if dto.Cc == 0 || dto.Phone == "" || dto.Code == "" {
		return vo.IncompleteParameters()
	}
	r := &register.WaRegistration{
		Lc:    dto.Lc,
		Lg:    dto.Lg,
		WAId:  dto.Phone,
		Proxy: dto.Socks5,
		DeEnv: register.AndroidBusinessVersion(dto.Signature, dto.Md5classes, dto.Key, dto.Version, "", "", "", "", ""),
	}
	v := &register.WAConfig{}
	cc := strconv.Itoa(int(dto.Cc))
	key := fmt.Sprintf("whatsapp:business-sms:%v%v", cc, dto.Phone)
	exists, err := db.Exists(key)
	if err != nil {
		fmt.Println(err.Error())
		return vo.AnErrorOccurred(err)
	}
	if exists {
		err := db.GETObj(key, v)
		if err != nil {
			fmt.Println(err.Error())
			return vo.AnErrorOccurred(err)
		}
		r.DeConfig = v
		fmt.Println("cache get is ok")
	} else {
		r.DeConfig = r.DeConfig.SetRegistrationVal()
	}
	resp, err := r.FinishBusinessRegistration(cc, dto.Phone, dto.Code)
	if err != nil {
		fmt.Println(err.Error())
		return vo.AnErrorOccurred(err)
	}
	if resp.Status == "ok" {
		Pin := GenPin()
		//username, _ := strconv.ParseInt(strconv.Itoa(int(dto.Cc))+dto.Phone, 10, 64)
		//go SetTwoPin(username, r.DeConfig.IdentityPubKey, r.DeConfig.IdentityPriKey, r.DeConfig.StaticPubKey, r.DeConfig.StaticPriKey, dto.Socks5, 10, Pin)
		return vo.Success(r.DeConfig.GenConfigJson(resp.EdgeRoutingInfo, strconv.Itoa(Pin)), "PLATFORM_10", "ok")
	}
	return vo.Success(resp, "PLATFORM_10", "ok")
}

// SendRegisterVerify 查询账号是否存在
func GetPhoneExistService(dto dto.SendVerifyCodeDto) vo.Resp {
	if dto.Cc == 0 || dto.Phone == "" {
		return vo.IncompleteParameters()
	}
	r := &register.WaRegistration{
		Lc:       "US",
		Lg:       "en",
		WAId:     dto.Phone,
		Proxy:    dto.Socks5,
		DeEnv:    register.AndroidVersion(dto.Signature, dto.Md5classes, dto.Key, dto.Version, "", "", "", "", ""),
		DeConfig: register.GenerateWAConfig("", "", "", ""),
	}
	r.DeConfig = r.DeConfig.SetRegistrationVal()
	//添加参数
	cc := strconv.Itoa(int(dto.Cc))
	resp, err := r.ExistsRequest(cc, dto.Phone, dto.RegType)
	if err != nil {
		fmt.Println(err.Error())
		return vo.AnErrorOccurred(err)
	}
	return vo.Success(resp, "ANDROID", "ok")
}

// GetBusinessPhoneExistService 查询商业版账号是否存在
func GetBusinessPhoneExistService(dto dto.SendVerifyCodeDto) vo.Resp {
	if dto.Cc == 0 || dto.Phone == "" {
		return vo.IncompleteParameters()
	}
	r := &register.WaRegistration{
		Lc:       "US",
		Lg:       "en",
		WAId:     dto.Phone,
		Proxy:    dto.Socks5,
		DeEnv:    register.AndroidBusinessVersion(dto.Signature, dto.Md5classes, dto.Key, dto.Version, "", "", "", "", ""),
		DeConfig: register.GenerateWAConfig("", "", "", ""),
	}
	r.DeConfig = r.DeConfig.SetRegistrationVal()
	//添加参数
	cc := strconv.Itoa(int(dto.Cc))
	resp, err := r.BusinessExistRequest(cc, dto.Phone, dto.RegType)
	if err != nil {
		fmt.Println(err.Error())
		return vo.AnErrorOccurred(err)
	}
	return vo.Success(resp, "PLATFORM_10", "ok")
}

func SetTwoPin(username int64, IdentityPubKey, IdentityPriKey, StaticPubKey, StaticPriKey, Socks5 string, platform, Code int) {
	url := "http://127.0.0.1:8002/"
	data := map[string]interface{}{
		"AuthHexData":    "",
		"EdgeRouting":    "CA0IAg==",
		"phone":          "",
		"expid":          "7d3d46e3-d985-484c-b444-b1de6cba0007",
		"cc":             "63",
		"sim_mcc":        "510",
		"sim_mnc":        "010",
		"id":             "=",
		"IdentityPriKey": IdentityPriKey,
		"IdentityPubKey": IdentityPubKey,
		"StaticPriKey":   StaticPriKey,
		"StaticPubKey":   StaticPubKey,
		"Hash":           "",
		"AuthBody": map[string]interface{}{
			"connect_type":  1,
			"push_name":     "ffggewaaz",
			"short_connect": false,
			"passive":       false,
			"username":      username,
			"user_agent": map[string]interface{}{
				"app_version": map[string]interface{}{
					"primary":    0,
					"secondary":  0,
					"tertiary":   0,
					"quaternary": 0,
				},
				"platform":                          platform,
				"os_version":                        "10",
				"manufacturer":                      "sailfish",
				"device":                            "sailfish",
				"os_build_number":                   "QP1A.191005.007.A3",
				"locale_language_iso_639_1":         "zh",
				"local_country_iso_3166_1_alpha_2":  "CN",
				"locale_country_iso_3166_1_alpha_2": "CN",
				"mnc":                               "010",
				"mcc":                               "510",
				"phone_id":                          "205ece34-689d-4bca-ba67-855d0dc5de95",
			},
		},
		"Socks5": Socks5,
	}
	payload, err := json.Marshal(data)
	if err != nil {
		panic(err)
	}
	req, err := http.NewRequest("POST", url+"ws/WALogin", bytes.NewBuffer(payload))
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println(err)
		return
	} else {
		resp.Body.Close()
	}

	data = map[string]interface{}{
		"code":  strconv.Itoa(Code),
		"email": "",
	}

	payload, err = json.Marshal(data)
	if err != nil {
		panic(err)
	}
	req, err = http.NewRequest("POST", url+"ws/profile/TwoVerify/"+strconv.FormatInt(username, 10), bytes.NewBuffer(payload))
	req.Header.Set("Content-Type", "application/json")

	client = &http.Client{}
	resp, err = client.Do(req)
	if err != nil {
		fmt.Println(err)
		return
	} else {
		resp.Body.Close()
	}

	resp, err = http.Get(url + "ws/LogOut/" + strconv.FormatInt(username, 10))

	if err != nil {
		fmt.Println(err)
		return
	} else {
		resp.Body.Close()
	}
	// do something with the response
}

func GenPin() int {
	rand.Seed(time.Now().UnixNano())  // 使用当前时间作为随机数生成器的种子
	num := rand.Intn(900000) + 100000 // 生成 100000-999999 之间的随机整数
	return num
}
