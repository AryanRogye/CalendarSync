package cli

import (
	"fmt"

	"github.com/AryanRogye/CalendarSync/internal/auth"
	"github.com/manifoldco/promptui"
)

// AskUserAction prompts the user to select between Sign in and Create password
func AskUserAction() {
	/// Prompts
	prompt := promptui.Select{
		Label: "Select Action",
		Items: []string{"Sign in", "Create password"},
	}

	_, result, err := prompt.Run()
	if err != nil {
		fmt.Printf("Prompt failed: %v\n", err)
		return
	}

	/// Handle what the user selects
	switch result {
	/// If Sign in
	case "Sign in":
		signIn()
	case "Create password":
		createPassword()
	default:
		fmt.Println("Invalid selection")
		return
	}
}

func signIn() {
	password, err := passwordPrompt()
	if err != nil {
		fmt.Printf("Error getting password: %v\n", err)
		return
	}
	verified, err := auth.CheckPassword(password)

	if err != nil {
		fmt.Printf("Error checking password: %v\n", err)
		return
	}

	if verified {
		fmt.Println("Password is correct!")
	} else {
		fmt.Println("Incorrect password.")
	}
}

func createPassword() {
	password, err := passwordPrompt()
	if err != nil {
		fmt.Printf("Error getting password: %v\n", err)
		return
	}
	err = auth.CreatePassword(password)
	if err != nil {
		fmt.Printf("Error creating password: %v\n", err)
		return
	}
	fmt.Println("Password created successfully.")
}

// / Opens a prompt where the input is masked
func passwordPrompt() (string, error) {
	prompt := promptui.Prompt{
		Label: "Enter Password",
		Mask:  '*',
	}
	password, err := prompt.Run()
	if err != nil {
		fmt.Printf("Prompt failed: %v\n", err)
		return "", err
	}
	fmt.Println("Password entered (hidden for security)")
	return password, nil
}
