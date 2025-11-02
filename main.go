package main

import (
	"fmt"
	"math/rand"
	// "bufio"
	// "os"
)

func main() {
	remaining := 3

	secret_number := rand.Intn(10)
	// fmt.Println("secret number is", secret_number)

	for {
		fmt.Printf("Your guess (you have %v guesses remaining): ", remaining)

		var users_guess int
		_, err := fmt.Scan(&users_guess)
		// fmt.Printf("n is %v, err is %v, users_guess is %v\n", n, err, users_guess)
		// bufio.NewReader(os.Stdin).ReadBytes('\n')
		if err != nil {
			continue
		}

		if users_guess == secret_number {
			fmt.Println("You guessed it!")
			break
		} else {
			fmt.Println("Your guess was not correct.")
			if users_guess < secret_number {
				fmt.Println("Your guess was too small.")
			} else {
				fmt.Println("Your guess was too large.")
			}
		}

		remaining -= 1
		if remaining == 0 {
			fmt.Println("No more guesses left.")
			break
		}
	}
}
