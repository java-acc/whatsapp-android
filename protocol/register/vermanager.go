// Author: Ken <kan.zhang-cn@hotmail.com>

package register

// 默认环境常量：从当前 WhatsApp Android 客户端 (2.26.46.83 / versionCode 264608349) 逆向得到。
//
// 推导方式（详见 protocol/register/KEY_DERIVATION.md）：
//   - WA_SIGNATURE：APK v1 签名证书 DER 的 base64（META-INF/*.DSA -> PKCS#7 -> X.509 DER）
//   - WA_KEY：PBKDF2(SHA1, password = "com.whatsapp" || res/drawable-hdpi-v4/about_logo.png,
//     salt = X.DnC.A00, iterations = 128, keyLen = 64)，对应反编译类 X.EEd.A01
//   - WA_MD5CLASSES：base64(MD5(classes.dex))，即注册请求里的 classes.dex 摘要
//   - WA_VERSION：客户端内置的公开版本标识（即注册/网络层使用的 app_version 取值）
//
// AndroidVersion / AndroidBusinessVersion 的入参仍可覆盖这些默认值。
const (
	WA_SIGNATURE  = "MIIDMjCCAvCgAwIBAgIETCU2pDALBgcqhkjOOAQDBQAwfDELMAkGA1UEBhMCVVMxEzARBgNVBAgTCkNhbGlmb3JuaWExFDASBgNVBAcTC1NhbnRhIENsYXJhMRYwFAYDVQQKEw1XaGF0c0FwcCBJbmMuMRQwEgYDVQQLEwtFbmdpbmVlcmluZzEUMBIGA1UEAxMLQnJpYW4gQWN0b24wHhcNMTAwNjI1MjMwNzE2WhcNNDQwMjE1MjMwNzE2WjB8MQswCQYDVQQGEwJVUzETMBEGA1UECBMKQ2FsaWZvcm5pYTEUMBIGA1UEBxMLU2FudGEgQ2xhcmExFjAUBgNVBAoTDVdoYXRzQXBwIEluYy4xFDASBgNVBAsTC0VuZ2luZWVyaW5nMRQwEgYDVQQDEwtCcmlhbiBBY3RvbjCCAbgwggEsBgcqhkjOOAQBMIIBHwKBgQD9f1OBHXUSKVLfSpwu7OTn9hG3UjzvRADDHj+AtlEmaUVdQCJR+1k9jVj6v8X1ujD2y5tVbNeBO4AdNG/yZmC3a5lQpaSfn+gEexAiwk+7qdf+t8Yb+DtX58aophUPBPuD9tPFHsMCNVQTWhaRMvZ1864rYdcq7/IiAxmd0UgBxwIVAJdgUI8VIwvMspK5gqLrhAvwWBz1AoGBAPfhoIXWmz3ey7yrXDa4V7l5lK+7+jrqgvlXTAs9B4JnUVlXjrrUWU/mcQcQgYC0SRZxI+hMKBYTt88JMozIpuE8FnqLVHyNKOCjrh4rs6Z1kW6jfwv6ITVi8ftiegEkO8yk8b6oUZCJqIPf4VrlnwaSi2ZegHtVJWQBTDv+z0kqA4GFAAKBgQDRGYtLgWh7zyRtQainJfCpiaUbzjJuhMgo4fVWZIvXHaSHBU1t5w//S0lDK2hiqkj8KpMWGywVov9eZxZy37V26dEqr/c2m5qZ0E+ynSu7sqUD7kGx/zeIcGT0H+KAVgkGNQCo5Uc0koLRWYHNtYoIvt5R3X6YZylbPftF/8ayWTALBgcqhkjOOAQDBQADLwAwLAIUAKYCp0d6z4QQdyN74JDfQ2WCyi8CFDUM4CaNB+ceVXdKtOrNTQcc0e+t"
	WA_KEY        = "RFObk0NHtvEmCSluaRRbWDCd+U7QqKWi2UB4qOr/hwE+PZWmlkSqG5JGRlMsJ5+LzShVq1XyyLwWk623gAyI/w=="
	WA_MD5CLASSES = "vNR06xTLtB6DvlauwIHkvw=="
	WA_VERSION    = "2.26.46.83"
)

// EnvironmentalManager 环境管理
type EnvironmentalManager struct {
	androidVersions map[int]*AndroidEnvBase
	iosVersions     map[int]string
}

// AndroidVersion 安卓普通版本
// 任一参数传空字符串时使用上面由逆向得到的默认值。
func AndroidVersion(Signature, Md5classes, Key, Version, OsName, OsVersion, Manufacturer, DeviceName, BuildVersion string) Env {
	if Signature == "" {
		Signature = WA_SIGNATURE
	}
	if Md5classes == "" {
		Md5classes = WA_MD5CLASSES
	}
	if Key == "" {
		Key = WA_KEY
	}
	if Version == "" {
		Version = WA_VERSION
	}
	envVal := &AndroidEnvBase{
		SIGNATURE:    Signature,  // 默认 WA_SIGNATURE（APK 签名证书 DER base64）
		KEY:          Key,        // 默认 WA_KEY（PBKDF2(pkg+logo, salt, 128, 64)）
		MD5CLASSES:   Md5classes, // 默认 WA_MD5CLASSES = base64(MD5(classes.dex))
		VERSION:      Version,    // 默认 WA_VERSION（客户端 app_version 标识）
		OSNAME:       "Android",
		MANUFACTURER: "Google",
		DEVICENAME:   "Pixel_4a_(5G)",
		OSVERSION:    "11",
		BUILDVERSION: "google-user 7.1.2 20171130.276299 release-keys",
	}

	if OsName != "" {
		envVal.OSNAME = OsName
	}
	if OsVersion != "" {
		envVal.OSVERSION = OsVersion
	}
	if Manufacturer != "" {
		envVal.MANUFACTURER = Manufacturer
	}
	if DeviceName != "" {
		envVal.DEVICENAME = DeviceName
	}
	if BuildVersion != "" {
		envVal.BUILDVERSION = BuildVersion
	}
	return envVal
}

/*func AndroidVersion() Env {
	return &AndroidEnvBase{
		SIGNATURE:    "MIIDMjCCAvCgAwIBAgIETCU2pDALBgcqhkjOOAQDBQAwfDELMAkGA1UEBhMCVVMxEzARBgNVBAgTCkNhbGlmb3JuaWExFDASBgNVBAcTC1NhbnRhIENsYXJhMRYwFAYDVQQKEw1XaGF0c0FwcCBJbmMuMRQwEgYDVQQLEwtFbmdpbmVlcmluZzEUMBIGA1UEAxMLQnJpYW4gQWN0b24wHhcNMTAwNjI1MjMwNzE2WhcNNDQwMjE1MjMwNzE2WjB8MQswCQYDVQQGEwJVUzETMBEGA1UECBMKQ2FsaWZvcm5pYTEUMBIGA1UEBxMLU2FudGEgQ2xhcmExFjAUBgNVBAoTDVdoYXRzQXBwIEluYy4xFDASBgNVBAsTC0VuZ2luZWVyaW5nMRQwEgYDVQQDEwtCcmlhbiBBY3RvbjCCAbgwggEsBgcqhkjOOAQBMIIBHwKBgQD9f1OBHXUSKVLfSpwu7OTn9hG3UjzvRADDHj+AtlEmaUVdQCJR+1k9jVj6v8X1ujD2y5tVbNeBO4AdNG/yZmC3a5lQpaSfn+gEexAiwk+7qdf+t8Yb+DtX58aophUPBPuD9tPFHsMCNVQTWhaRMvZ1864rYdcq7/IiAxmd0UgBxwIVAJdgUI8VIwvMspK5gqLrhAvwWBz1AoGBAPfhoIXWmz3ey7yrXDa4V7l5lK+7+jrqgvlXTAs9B4JnUVlXjrrUWU/mcQcQgYC0SRZxI+hMKBYTt88JMozIpuE8FnqLVHyNKOCjrh4rs6Z1kW6jfwv6ITVi8ftiegEkO8yk8b6oUZCJqIPf4VrlnwaSi2ZegHtVJWQBTDv+z0kqA4GFAAKBgQDRGYtLgWh7zyRtQainJfCpiaUbzjJuhMgo4fVWZIvXHaSHBU1t5w//S0lDK2hiqkj8KpMWGywVov9eZxZy37V26dEqr/c2m5qZ0E+ynSu7sqUD7kGx/zeIcGT0H+KAVgkGNQCo5Uc0koLRWYHNtYoIvt5R3X6YZylbPftF/8ayWTALBgcqhkjOOAQDBQADLwAwLAIUAKYCp0d6z4QQdyN74JDfQ2WCyi8CFDUM4CaNB+ceVXdKtOrNTQcc0e+t",
		KEY:          "RFObk0NHtvEmCSluaRRbWDCd+U7QqKWi2UB4qOr/hwE+PZWmlkSqG5JGRlMsJ5+LzShVq1XyyLwWk623gAyI/w==",
		MD5CLASSES:   "FvBkNweJGf4WVuHWSU793g==",
		VERSION:      "2.21.15.16",
		OSNAME:       "Android",
		MANUFACTURER: "Google",
		DEVICENAME:   "Pixel_4a_(5G)",
		OSVERSION:    "11",
		BUILDVERSION: "google-user 7.1.2 20171130.276299 release-keys",
	}
}*/
/*return &AndroidEnvBase{
	SIGNATURE:    "MIIDMjCCAvCgAwIBAgIETCU2pDALBgcqhkjOOAQDBQAwfDELMAkGA1UEBhMCVVMxEzARBgNVBAgTCkNhbGlmb3JuaWExFDASBgNVBAcTC1NhbnRhIENsYXJhMRYwFAYDVQQKEw1XaGF0c0FwcCBJbmMuMRQwEgYDVQQLEwtFbmdpbmVlcmluZzEUMBIGA1UEAxMLQnJpYW4gQWN0b24wHhcNMTAwNjI1MjMwNzE2WhcNNDQwMjE1MjMwNzE2WjB8MQswCQYDVQQGEwJVUzETMBEGA1UECBMKQ2FsaWZvcm5pYTEUMBIGA1UEBxMLU2FudGEgQ2xhcmExFjAUBgNVBAoTDVdoYXRzQXBwIEluYy4xFDASBgNVBAsTC0VuZ2luZWVyaW5nMRQwEgYDVQQDEwtCcmlhbiBBY3RvbjCCAbgwggEsBgcqhkjOOAQBMIIBHwKBgQD9f1OBHXUSKVLfSpwu7OTn9hG3UjzvRADDHj+AtlEmaUVdQCJR+1k9jVj6v8X1ujD2y5tVbNeBO4AdNG/yZmC3a5lQpaSfn+gEexAiwk+7qdf+t8Yb+DtX58aophUPBPuD9tPFHsMCNVQTWhaRMvZ1864rYdcq7/IiAxmd0UgBxwIVAJdgUI8VIwvMspK5gqLrhAvwWBz1AoGBAPfhoIXWmz3ey7yrXDa4V7l5lK+7+jrqgvlXTAs9B4JnUVlXjrrUWU/mcQcQgYC0SRZxI+hMKBYTt88JMozIpuE8FnqLVHyNKOCjrh4rs6Z1kW6jfwv6ITVi8ftiegEkO8yk8b6oUZCJqIPf4VrlnwaSi2ZegHtVJWQBTDv+z0kqA4GFAAKBgQDRGYtLgWh7zyRtQainJfCpiaUbzjJuhMgo4fVWZIvXHaSHBU1t5w//S0lDK2hiqkj8KpMWGywVov9eZxZy37V26dEqr/c2m5qZ0E+ynSu7sqUD7kGx/zeIcGT0H+KAVgkGNQCo5Uc0koLRWYHNtYoIvt5R3X6YZylbPftF/8ayWTALBgcqhkjOOAQDBQADLwAwLAIUAKYCp0d6z4QQdyN74JDfQ2WCyi8CFDUM4CaNB+ceVXdKtOrNTQcc0e+t",
	KEY:          "RFObk0NHtvEmCSluaRRbWDCd+U7QqKWi2UB4qOr/hwE+PZWmlkSqG5JGRlMsJ5+LzShVq1XyyLwWk623gAyI/w==",
	MD5CLASSES:   "9tTGsATRDFr2hlNVLf61Ng==",
	VERSION:      "2.21.1.13",
	OSNAME:       "Android",
	MANUFACTURER: "samsung",
	DEVICENAME:   "star2lte",
	OSVERSION:    "8.0.0",
	BUILDVERSION: "star2ltexx-user 8.0.0 R16NW G965FXXU1ARCC release-keys",
}*/

/*return &AndroidEnvBase{
	SIGNATURE:    "MIIDMjCCAvCgAwIBAgIETCU2pDALBgcqhkjOOAQDBQAwfDELMAkGA1UEBhMCVVMxEzARBgNVBAgTCkNhbGlmb3JuaWExFDASBgNVBAcTC1NhbnRhIENsYXJhMRYwFAYDVQQKEw1XaGF0c0FwcCBJbmMuMRQwEgYDVQQLEwtFbmdpbmVlcmluZzEUMBIGA1UEAxMLQnJpYW4gQWN0b24wHhcNMTAwNjI1MjMwNzE2WhcNNDQwMjE1MjMwNzE2WjB8MQswCQYDVQQGEwJVUzETMBEGA1UECBMKQ2FsaWZvcm5pYTEUMBIGA1UEBxMLU2FudGEgQ2xhcmExFjAUBgNVBAoTDVdoYXRzQXBwIEluYy4xFDASBgNVBAsTC0VuZ2luZWVyaW5nMRQwEgYDVQQDEwtCcmlhbiBBY3RvbjCCAbgwggEsBgcqhkjOOAQBMIIBHwKBgQD9f1OBHXUSKVLfSpwu7OTn9hG3UjzvRADDHj+AtlEmaUVdQCJR+1k9jVj6v8X1ujD2y5tVbNeBO4AdNG/yZmC3a5lQpaSfn+gEexAiwk+7qdf+t8Yb+DtX58aophUPBPuD9tPFHsMCNVQTWhaRMvZ1864rYdcq7/IiAxmd0UgBxwIVAJdgUI8VIwvMspK5gqLrhAvwWBz1AoGBAPfhoIXWmz3ey7yrXDa4V7l5lK+7+jrqgvlXTAs9B4JnUVlXjrrUWU/mcQcQgYC0SRZxI+hMKBYTt88JMozIpuE8FnqLVHyNKOCjrh4rs6Z1kW6jfwv6ITVi8ftiegEkO8yk8b6oUZCJqIPf4VrlnwaSi2ZegHtVJWQBTDv+z0kqA4GFAAKBgQDRGYtLgWh7zyRtQainJfCpiaUbzjJuhMgo4fVWZIvXHaSHBU1t5w//S0lDK2hiqkj8KpMWGywVov9eZxZy37V26dEqr/c2m5qZ0E+ynSu7sqUD7kGx/zeIcGT0H+KAVgkGNQCo5Uc0koLRWYHNtYoIvt5R3X6YZylbPftF/8ayWTALBgcqhkjOOAQDBQADLwAwLAIUAKYCp0d6z4QQdyN74JDfQ2WCyi8CFDUM4CaNB+ceVXdKtOrNTQcc0e+t",
	KEY:          "RFObk0NHtvEmCSluaRRbWDCd+U7QqKWi2UB4qOr/hwE+PZWmlkSqG5JGRlMsJ5+LzShVq1XyyLwWk623gAyI/w==",
	MD5CLASSES:   "MQw8OoeX5C6SG2akuqJIOA==", //9tTGsATRDFr2hlNVLf61Ng==
	VERSION:      "2.21.12.21",
	OSNAME:       "Android",
	MANUFACTURER: "google",
	DEVICENAME:   "G011A",
	OSVERSION:    "7.1.2",
	BUILDVERSION: "google-user 7.1.2 20171130.276299 release-keys",
}*/

// AndroidBusinessVersion 安卓商业版本
// AndroidBusinessVersion 安卓商业版本
// 入参为空时回退到逆向得到的默认值；注意商业版 (com.whatsapp.w4b) 的
// KEY / MD5CLASSES 与普通版不同，需由调用方按实际 APK 覆盖。
func AndroidBusinessVersion(Signature, Md5classes, Key, Version, OsName, OsVersion, Manufacturer, DeviceName, BuildVersion string) Env {
	if Signature == "" {
		Signature = WA_SIGNATURE
	}
	if Md5classes == "" {
		Md5classes = WA_MD5CLASSES
	}
	if Key == "" {
		Key = WA_KEY
	}
	if Version == "" {
		Version = WA_VERSION
	}
	envVal := &AndroidEnvBase{
		SIGNATURE:    Signature,  // 默认 WA_SIGNATURE
		KEY:          Key,        // 默认 WA_KEY（商业版应覆盖）
		MD5CLASSES:   Md5classes, // 默认 WA_MD5CLASSES（商业版应覆盖）
		VERSION:      Version,    // 默认 WA_VERSION
		OSNAME:       "SMBA",
		MANUFACTURER: "Google",
		DEVICENAME:   "Pixel_4s_(5G)",
		OSVERSION:    "10",
		BUILDVERSION: "google-user 7.1.2 20191130.276199 release-keys",
	}
	if OsName != "" {
		envVal.OSNAME = OsName
	}
	if OsVersion != "" {
		envVal.OSVERSION = OsVersion
	}
	if Manufacturer != "" {
		envVal.MANUFACTURER = Manufacturer
	}
	if DeviceName != "" {
		envVal.DEVICENAME = DeviceName
	}
	if BuildVersion != "" {
		envVal.BUILDVERSION = BuildVersion
	}
	return envVal
}
