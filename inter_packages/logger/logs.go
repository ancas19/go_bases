package logger

import (
	"fmt"
	"log"
	"os"
	"time"
)

func PrintLogs() {
	date := time.Now()
	log.Println("======================Error================")
	//log.Fatal("Esto va a terminar la aplicacion")
	//log.Panic("sdsdsdsd")
	file, err := os.Create(fmt.Sprintf("myLog-%d.log", date.UnixNano()))
	if err != nil {
		panic(err)
	}

	l := log.New(file, "success: ", log.LstdFlags|log.Lshortfile)
	l.Println("Esto es un error en el Logger")
	l.SetPrefix("Error: ")
	l.Println("Esto es un error en el Logger")
}
