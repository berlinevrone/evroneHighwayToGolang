package lesson1

import (
	"encoding/json"
	"fmt"
	"os"
)

func Task2() {
	args := os.Args[1:]
	if len(args) == 0 {
		fmt.Println("no arguments")
		return
	}

	if len(args) > 1 {
		fmt.Println("too many arguments")
		return
	}

	filename := args[0]
	content, err := os.ReadFile(filename)
	if err != nil {
		fmt.Println(fmt.Errorf("error reading file: %w", err))
		return
	}

	var data map[string]interface{}
	err = json.Unmarshal(content, &data)
	if err != nil {
		fmt.Println(fmt.Errorf("error decoding JSON: %w", err))
		return
	}

	inputKey := "input"
	fmt.Println("Input keys. Enter 'exit' to exit")
	for {
		_, err = fmt.Scanln(&inputKey)
		if err != nil {
			fmt.Println(fmt.Errorf("error reading input: %w", err))
			return
		}

		if inputKey == "exit" {
			break
		}

		if value := data[inputKey]; value != nil {
			fmt.Println(value)
		} else {
			fmt.Println("Key not found")
		}
	}
	fmt.Println("Exit")
}
