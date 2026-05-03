package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	ctx := context.Background()
	ctx = context.WithValue(ctx, "my-key", "PERRO")
	viewContext(ctx)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	go myProcess(ctx)
	select {
	case <-ctx.Done():
		fmt.Println(ctx.Err())
	}

}

func viewContext(ctx context.Context) {
	fmt.Printf("My value is %s\n", ctx.Value("my-key"))
}

func myProcess(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			fmt.Println("Ohh, time out")
			return
		default:
			fmt.Println("Doing my work")
		}
		time.Sleep(500 * time.Millisecond)
	}
}
