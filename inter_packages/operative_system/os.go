package operativesystem

import (
	"fmt"
	"os"
)

func OperatingSystem() {

	file, err := os.Open("./operative_system/miFile.txt")
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	data := make([]byte, 2000)
	count, err1 := file.Read(data)
	if err1 != nil {
		fmt.Println(err1)
		os.Exit(1)
	}
	fmt.Printf("read %d, bytes: %q\n", count, data[:count])
	file.Close()

	file, err = os.OpenFile("./operative_system/miFile.txt", os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0644)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	defer file.Close()
	data1 := []byte{}
	for i := 0; i < 10; i++ {
		data1 = append(data1, []byte("Data a escribir\n")...)
	}
	_, err = file.Write(data1)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	fmt.Println("Variables de entorno")
	os.Setenv("MI_ENV", "boludooo")
	env1 := os.Getenv("MI_ENV")
	fmt.Println(env1)
	fmt.Println(os.Getwd())

	env, ok := os.LookupEnv("USERNAME")
	fmt.Println(env, ok)

	env, ok = os.LookupEnv("BOLUDOO")
	fmt.Println(env, ok)

	os.Setenv("DB_USERNAME", "nahuel")
	os.Setenv("DB_PASSWORD", "nahuel")
	os.Setenv("DB_HOST", "nahuel127.0.0.1")
	os.Setenv("DB_PORT", "44")
	os.Setenv("DB_NAME", "nahuel")

	// ${var} or $var
	dbURL := os.ExpandEnv("mongodb://${DB_USERNAME}:${DB_PASSWORD}@${DB_PORT}/${DB_NAME}")
	fmt.Println(dbURL)
}
