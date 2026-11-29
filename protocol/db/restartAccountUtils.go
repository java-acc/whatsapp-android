// Author: Ken <kan.zhang-cn@hotmail.com>

package db

import (
	"fmt"
	"ws-go/api/dto"
)

func AddAliveAccount(dto dto.LoginDto) (err error) {
	accountDb, _, err := initAccountDB()
	if err != nil {
		fmt.Println(err)
		return
	}
	err = InsertAliveAccountInDb(accountDb, dto)
	return
}

func IsExistAliveAccount(username uint64) bool {
	accountDb, _, err := initAccountDB()
	if err != nil {
		fmt.Println(err)
		return false
	}
	isExist := IsExitAliveAccountInDb(accountDb, username)
	return isExist
}

func DeleteAliveAccount(username uint64) (err error) {
	accountDb, _, err := initAccountDB()
	if err != nil {
		fmt.Println(err)
		return err
	}
	err = DelLogoutAccountInDb(accountDb, username)
	if err != nil {
		return err
	}
	return nil
}

func StoreServerPublicKey(hash []byte) (err error) {
	accountDb, _, err := initAccountDB()
	if err != nil {
		fmt.Println(err)
		return
	}
	err = StoreServerPubKeyInDb(accountDb, hash)
	return
}

func GetServerPublicKey() (hash string, err error) {
	accountDb, _, err := initAccountDB()
	if err != nil {
		fmt.Println(err)
		return "", err
	}
	result, err := GetServerPubKeyInDb(accountDb)
	if err != nil {
		return "", err
	}
	fmt.Println("GetServerPublicKey：", result)
	return result, nil
}
