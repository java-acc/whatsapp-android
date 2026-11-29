// Author: Ken <kan.zhang-cn@hotmail.com>

package db

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strconv"
	"sync"

	"ws-go/api/dto"
	"ws-go/protocol/define"

	"github.com/gogf/gf/database/gdb"
)

const (
	sqlCreateAccount = "CREATE TABLE account (_id INTEGER PRIMARY KEY AUTOINCREMENT, phone INTEGER, dto BLOB)"
	sqlCreateSPK     = "CREATE TABLE spk (_id INTEGER PRIMARY KEY AUTOINCREMENT, server_pub_key BLOB)"
)

var createAccountTablesLock sync.Mutex

// createAccountTables 新建表
func createAccountTables(db gdb.DB) {
	defer func() {
		if err := recover(); err != nil {
			fmt.Println("run web error:createAccountTables", err)
		}
	}()
	if db == nil {
		return
	}
	createAccountTablesLock.Lock()
	defer createAccountTablesLock.Unlock()
	// create tables
	// create identities table
	_, err := db.Exec(sqlCreateAccount)
	if err != nil {
		log.Println("createAccountTables: create account", err)
		return
	}
	_, err = db.Exec(sqlCreateSPK)
	if err != nil {
		log.Println("createAccountTables: create account", err)
		return
	}
}

// checkAccountDatabase
func checkAccountDatabase() bool {
	dbPath := fmt.Sprintf("%s/accountDb", define.DefaultDbPath)
	fmt.Println("check AccountDatabase dbPath ==> ", dbPath)
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		return false
	}
	fmt.Println("check AccountDatabase")
	return true
}

// 判断文件或文件夹是否存在
func isExist(path string) bool {
	_, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return false
		}
	}
	return true
}

// initAccountDB
func initAccountDB() (gdb.DB, bool, error) {
	defer func() {
		if err := recover(); err != nil {
			fmt.Println("run web error:initAccountDB", err)
		}
	}()
	var accountDb gdb.DB
	dbPath := fmt.Sprintf("%s/accountDb", define.DefaultDbPath)
	// init databases
	gdb.AddConfigNode(define.DefaultDbPath, gdb.ConfigNode{
		Type:    "sqlite",
		Charset: "utf8",
		Link:    dbPath,
	})
	// connect databases
	if db, err := gdb.New(define.DefaultDbPath); err != nil {
		log.Println(err.Error())
		return nil, false, err
	} else {
		accountDb = db
	}
	var needInit bool
	// exist databases file
	if !checkAccountDatabase() {
		if !isExist(define.DefaultDbPath) {
			err := os.MkdirAll(define.DefaultDbPath, 0777)
			if err != nil {
				fmt.Println("mkdir error ", err.Error())
				return nil, false, err
			}
		}
		// create tables
		createAccountTables(accountDb)
		// needInit
		fmt.Println("need Init Database")
		needInit = true
	}
	return accountDb, needInit, nil
}

func GetAccountDb() (gdb.DB, error) {
	dbPath := fmt.Sprintf("%s/accountDb", define.DefaultDbPath)
	if !isExist(dbPath) {
		return nil, fmt.Errorf("database not exist")
	}
	gdb.AddConfigNode(define.DefaultDbPath, gdb.ConfigNode{
		Type:    "sqlite",
		Charset: "utf8",
		Link:    dbPath,
	})
	if db, err := gdb.New(define.DefaultDbPath); err != nil {
		log.Println(err.Error())
		return nil, err
	} else {
		return db, nil
	}
}

func InsertAliveAccountInDb(db gdb.DB, o dto.LoginDto) error {
	objBytes, err := json.Marshal(o)
	if err != nil {
		log.Fatal(err)
		return err
	}
	username := strconv.FormatUint(*o.AuthBody.Username, 10)
	log.Println("要插入DB的账号", username)
	insetData := gdb.Map{}
	insetData["phone"] = username
	insetData["dto"] = objBytes
	accountModel := db.Model("account")
	// insert

	isExist, err := accountModel.Count("phone=?", username)
	if isExist > 0 {
		// update
		_, err = accountModel.Update(insetData)
		if err != nil {
			log.Println("SaveIdentity error", err)
			return err
		}
	} else {
		// insert
		_, err = accountModel.Insert(insetData)
		if err != nil {
			log.Println("SaveIdentity error", err)
			return err
		}
	}
	return nil
}

func IsExitAliveAccountInDb(db gdb.DB, username uint64) bool {
	phone := strconv.FormatUint(username, 10)
	accountModel := db.Model("account")
	isExist, err := accountModel.Count("phone=?", phone)
	if err != nil {
		log.Println("IsExitAliveAccountInDb error", err)
		return false
	}
	if isExist > 0 {
		return true
	}
	return false
}

func DelLogoutAccountInDb(db gdb.DB, username uint64) error {
	defer func() {
		if err := recover(); err != nil {
			fmt.Println("run web error:RemovePreKey", err)
		}
	}()
	_, err := db.Model("account").Fields("dto").Delete("phone=?", username)
	if err != nil {
		log.Println("DelLogoutAccountInDb error", err)
		return err
	}
	return nil
}

func GetAliveAccountInDb(db gdb.DB) ([]*dto.LoginDto, error) {
	var result []*dto.LoginDto
	rows, err := db.Model("account").Fields("dto").All()
	if err != nil {
		log.Println("GetAliveAccountInDb error", err)
		return nil, err
	}
	// 遍历结果
	for _, row := range rows {
		dtoBytes := row["dto"].Bytes()
		var obj dto.LoginDto
		err := json.Unmarshal(dtoBytes, &obj)
		if err != nil {
			return nil, err
		} //
		fmt.Printf("Retrieved object: %+v\n", obj)
		result = append(result, &obj)
	}
	return result, nil
}

func StoreServerPubKeyInDb(db gdb.DB, pubKey []byte) error {
	hash := base64.StdEncoding.EncodeToString(pubKey)
	insetData := gdb.Map{}
	insetData["_id"] = 1
	insetData["server_pub_key"] = hash
	spkModel := db.Model("spk")
	// insert

	isExist, err := spkModel.Count("_id=?", 1)
	if isExist > 0 {
		// update
		_, err = spkModel.Update(insetData)
		if err != nil {
			log.Println("SaveSpk error", err)
			return err
		}
	} else {
		// insert
		_, err = spkModel.Insert(insetData)
		if err != nil {
			log.Println("SaveSpk error", err)
			return err
		}
	}
	return nil
}

func GetServerPubKeyInDb(db gdb.DB) (string, error) {
	var result string
	rows, err := db.Model("spk").Fields("server_pub_key").All()
	if err != nil {
		log.Println("GetServerPubKeyInDb error", err)
		return "", err
	}
	// 遍历结果
	for _, row := range rows {
		spk := row["server_pub_key"].Bytes()
		result = string(spk)
		fmt.Println("server_pub_key object: ", result)
	}
	return result, nil
}
