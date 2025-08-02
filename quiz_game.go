package main

import "fmt"
import "os"

func main() {
	var name string
	var age uint8
	
	fmt.Print("\nWelcome to the Quiz Game!!\nEnter Username: ")
	fmt.Scan(&name)
	fmt.Printf("%s, Nice meeting you...\nHow old are you? ", name)
	fmt.Scan(&age)
	
	if age>=18 {
		fmt.Println("Hooray, Let's rolll!")
	} else if age >= 90 {
		fmt.Println("Huh? Are you sure you're not lying")
	} else {
		fmt.Println("Uh Ohh, come back when you turn 18 kiddo! Ba-Bye!")
		os.Exit(0)
	}
}