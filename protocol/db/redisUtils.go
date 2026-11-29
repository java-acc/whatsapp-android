// Author: Ken <kan.zhang-cn@hotmail.com>

package db

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"ws-go/api/dto"

	"github.com/gogf/gf/frame/g"
	"github.com/gomodule/redigo/redis"
)

const (
	REDIS_OPERATION_SET     = "SET"
	REDIS_OPERATION_GET     = "GET"
	REDIS_OPERATION_EXISTS  = "EXISTS"
	REDIS_OPERATION_DELETE  = "DEL"
	REDIS_OPERATION_HSET    = "HSET"
	REDIS_OPERATION_HVALUES = "HVALS"
	REDIS_OPERATION_HDEL    = "HDEL"
	ALIVE_ACCOUNT           = "ALIVE_ACCOUNT"
)

// NewRedisPool 返回redis连接池
func NewRedisPool() *redis.Pool {
	conf := g.Cfg().GetString("redis.default")
	fmt.Println("redis.default", conf)
	v := strings.Split(conf, ":")
	cf := strings.Split(v[1], ",")
	ps := ""
	if len(cf) > 2 {
		ps = cf[2]
	}
	d, _ := strconv.Atoi(cf[1])
	return &redis.Pool{
		MaxActive:   0,
		MaxIdle:     0,
		IdleTimeout: 5000 * time.Second,
		Dial: func() (redis.Conn, error) {
			db := redis.DialDatabase(d)
			pass := redis.DialPassword(ps)
			c, err := redis.DialURL("redis://"+v[0], db, pass)
			if err != nil {
				return nil, fmt.Errorf("redis connection error: %s", err)
			}
			return c, err
		},
		TestOnBorrow: func(c redis.Conn, t time.Time) error {
			_, err := c.Do("PING")
			if err != nil {
				return fmt.Errorf("ping redis error: %s", err)
			}
			return nil
		},
	}
}

/*
*
定义推送结构
*/
type PushMsg struct {
	UserName uint64
	Type     int
	Time     int64
	Data     interface{}
	Text     string
}

/***
* 发送队例
 */
func PushQueue(i interface{}) {
	// queueName := g.Cfg().GetString("redis.topic")
	// if i == nil {
	// 	return
	// }
	// con := NewRedisPool().Get()
	// defer con.Close()
	// _, err := con.Do("rpush", queueName, gconv.String(i))
	// if err != nil {
	// 	fmt.Println("redis连接异常", err.Error())
	// }
}

func SETExpirationObj(k string, i interface{}, expiration int64) error {
	// redisConn := NewRedisPool().Get()
	// defer redisConn.Close()
	// iData, err := gjson.Encode(i)
	// if err != nil {
	// 	return err
	// }
	// var result interface{}
	// if expiration > 0 {
	// 	result, err = redisConn.Do(REDIS_OPERATION_SET, k, iData, "EX", expiration)
	// } else {
	// 	result, err = redisConn.Do(REDIS_OPERATION_SET, k, iData)
	// }

	// if err != nil {
	// 	//logger.Errorln(err)
	// 	return err
	// }
	// if gconv.String(result) == "OK" {
	// 	return nil
	// }
	// return errors.New(gconv.String(result))
	return nil
}

func SETObj(k string, i interface{}) error {
	// redisConn := NewRedisPool().Get()
	// defer redisConn.Close()
	// iData, err := gjson.Encode(i)
	// if err != nil {
	// 	return err
	// }
	// result, err := redisConn.Do(REDIS_OPERATION_SET, k, iData)
	// if err != nil {
	// 	//logger.Errorln(err)
	// 	return err
	// }
	// if gconv.String(result) == "OK" {
	// 	return nil
	// }
	// return errors.New(gconv.String(result))
	return nil
}

func GETObj(k string, i interface{}) error {
	// redisConn := NewRedisPool().Get()
	// defer redisConn.Close()
	// _var, err := redisConn.Do(REDIS_OPERATION_GET, k)
	// if err != nil {
	// 	return err
	// }
	// err = gjson.DecodeTo(_var, &i)
	// if err != nil {
	// 	return err
	// }
	return nil
}

func DelObj(k string) error {
	// redisConn := NewRedisPool().Get()
	// defer redisConn.Close()
	// _, err := redisConn.Do(REDIS_OPERATION_DELETE, k)
	// if err != nil {
	// 	return err
	// }
	return nil
}

func Exists(k string) (bool, error) {
	//检查是否存在key值
	// redisConn := NewRedisPool().Get()
	// defer redisConn.Close()
	// exists, err := redisConn.Do(REDIS_OPERATION_EXISTS, k)
	// if err != nil {
	// 	fmt.Println("illegal exception")
	// 	return false, err
	// }
	// //fmt.Printf("exists or not: %v \n", exists)
	// if exists.(int64) == 1 {
	// 	return true, nil
	// }
	return true, nil
}

func InsertAliveAccount(o dto.LoginDto) error {
	// redisConn := NewRedisPool().Get()
	// defer redisConn.Close()
	// objBytes, err := json.Marshal(o)
	// if err != nil {
	// 	log.Fatal(err)
	// 	return err
	// }
	// username := strconv.FormatUint(*o.AuthBody.Username, 10)
	// log.Println("要插入redis缓存的账号", username)
	// _, err = redisConn.Do(REDIS_OPERATION_HSET, ALIVE_ACCOUNT, username, objBytes)
	// if err != nil {
	// 	fmt.Println("illegal exception")
	// 	return err
	// }

	return nil
}

func GetAliveAccount() ([]*dto.LoginDto, error) {
	// redisConn := NewRedisPool().Get()
	// defer redisConn.Close()
	// // 获取并反序列化对象列表
	// values, err := redis.ByteSlices(redisConn.Do(REDIS_OPERATION_HVALUES, ALIVE_ACCOUNT))
	// if err != nil {
	// 	log.Fatal(err)
	// }

	// var result []*dto.LoginDto
	// for _, objBytes := range values {
	// 	var obj dto.LoginDto
	// 	err := json.Unmarshal(objBytes, &obj)
	// 	if err != nil {
	// 		return nil, err
	// 	}
	// 	fmt.Printf("Retrieved object: %+v\n", obj)
	// 	result = append(result, &obj)
	// }

	return nil, nil
}

func DelLogoutAccount(username uint64) error {
	// log.Println("删除redis缓存中的登录信息：", username)
	// redisConn := NewRedisPool().Get()
	// defer redisConn.Close()

	// usernameStr := strconv.FormatUint(username, 10)
	// _, err := redisConn.Do(REDIS_OPERATION_HDEL, ALIVE_ACCOUNT, usernameStr)
	// log.Println(err)
	// return err
	return nil
}
