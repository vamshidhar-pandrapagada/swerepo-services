package main

import "fmt"

func greeting() string {
	return "Hello from sidecar-service!"
}

func main() {
	fmt.Println(greeting())
}
