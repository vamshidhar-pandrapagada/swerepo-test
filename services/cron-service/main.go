package main

import "fmt"

func greeting() string {
	return "Hello from cron-service!"
}

func main() {
	fmt.Println(greeting())
}
