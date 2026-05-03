package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)

type Data struct {
	User User `json:"data"`
}

type User struct {
	Id        uint64 `json:"id"`
	Email     string `json:"email"`
	Firstname string `json:"first_name"`
	Lastname  string `json:"last_name"`
	Avatar    string `json:"avatar"`
}

type CreateUser struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type Token struct {
	Id    uint   `json:"id"`
	Token string `json:"token"`
}

const BASE = "https://reqres.in/api/users"

func main() {
	req, err := GetReqExample("https://dog.ceo/api/breeds/image/random")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(req))
	fmt.Println()
	req, err = Get(fmt.Sprintf("%s%s", BASE, "/2"))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(req))

	user, err := GetUser("10")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(user)
	fmt.Println("ID: ", user.Id)
	fmt.Println("Email: ", user.Email)
	fmt.Println("Firstname: ", user.Firstname)
	fmt.Println("Lastname: ", user.Lastname)
	fmt.Println("Avatar: ", user.Avatar)
	fmt.Println("====================POST==================")
	userNew := CreateUser{
		Email:    "andres@email.com",
		Password: "Padadasd",
	}
	resp, err := Post(BASE, userNew)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(resp))
}

func GetReqExample(url string) ([]byte, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	return body, err
}

func Get(url string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("x-api-key", "reqres_b56a8afc89904a1ea513f269c901e7f8")
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode > 299 {
		return nil, fmt.Errorf("Status code %d", resp.StatusCode)
	}
	defer resp.Body.Close()
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	return responseBody, err
}

func GetUser(userId string) (*User, error) {
	req, err := Get(fmt.Sprintf("%s/%s", BASE, userId))
	if err != nil {
		return nil, err
	}
	var dataResponse Data
	if err := json.Unmarshal(req, &dataResponse); err != nil {
		return nil, err
	}
	return &dataResponse.User, err
}

func Post(url string, data interface{}) ([]byte, error) {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}
	req.Header.Set("x-api-key", "reqres_b56a8afc89904a1ea513f269c901e7f8")
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode > 299 {
		return nil, fmt.Errorf("Status code %d", resp.StatusCode)
	}
	defer resp.Body.Close()
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	return responseBody, err
}
