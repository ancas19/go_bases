package main

import (
	"fmt"
	"log"
	"os"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
)

type User struct {
	Firstname string `json:"firstname"`
	Lastname  string `json:"lastname"`
	Mail      string `json:"mail"`
	Age       string `json:"age"`
}

func main() {
	id := uuid.New()
	fmt.Println(id)

	id2 := uuid.NewString()
	fmt.Println(id2)

	fmt.Println(os.Getenv("MY_ENV_1"))
	fmt.Println(os.Getenv("MY_ENV_2"))
	fmt.Println(os.Getenv("MY_ENV_3"))
	if err := godotenv.Load("otherFolder/.var"); err != nil {
		fmt.Println(err)
		log.Panic()
	}
	fmt.Println(os.Getenv("MY_ENV_1"))
	fmt.Println(os.Getenv("MY_ENV_2"))
	fmt.Println(os.Getenv("MY_ENV_3"))

	myEnv, err := godotenv.Read("otherFolder/.env")
	if err != nil {
		return
	}
	fmt.Println(myEnv)

	if err := godotenv.Overload(); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(os.Getenv("MY_ENV_1"))
	fmt.Println(os.Getenv("MY_ENV_2"))
	fmt.Println(os.Getenv("MY_ENV_3"))

}
