package cli

import (
	"fmt"

	"github.com/AryanRogye/CalendarSync/internal/auth"
	"github.com/AryanRogye/CalendarSync/internal/session"
	"github.com/manifoldco/promptui"
)

type CliReturn struct {
	AuthenticationFailed bool
	ShouldQuit           bool
}

func AskUserToGenerateNewEncryptionKey() bool {
	prompt := promptui.Prompt{
		Label:     "No encryption key found. Would you like to generate a new one? (y/n)",
		IsConfirm: true,
	}

	result, err := prompt.Run()
	if err != nil {
		fmt.Printf("Prompt failed: %v\n", err)
		return false
	}

	if result != "y" && result != "Y" {
		fmt.Println("Encryption key is required to proceed.")
		return false
	}

	return true
}

// RunUserInteraction runs the user interaction loop until authentication or quit
func RunUserInteraction(encryptionKey []byte) session.Session {
	for {
		cliReturn, session := askUserAction(encryptionKey)
		if cliReturn.ShouldQuit {
			break
		}
		if session.Authenticated {
			return session
		}
		// Continue the loop on authentication failure to let user try again
	}

	return session.Session{Authenticated: false}
}

// AskUserAction prompts the user to select between Sign in and Create password
func askUserAction(encryptionKey []byte) (CliReturn, session.Session) {
	/// Prompts
	prompt := promptui.Select{
		Label: "Select Action",
		Items: []string{"Sign in", "Create password", "Clear Apple Calendar Credentials", "Quit"},
	}

	_, result, err := prompt.Run()
	if err != nil {
		fmt.Printf("Prompt failed: %v\n", err)
		return CliReturn{AuthenticationFailed: true, ShouldQuit: true}, session.Session{Authenticated: false}
	}

	if result == "Quit" {
		return CliReturn{AuthenticationFailed: false, ShouldQuit: true}, session.Session{Authenticated: false}
	}

	/// if We have a valid, password or not
	authenticated := handleAuth(result)

	if result == "Clear Apple Calendar Credentials" {
		/// After clearing, just return to main loop
		return CliReturn{AuthenticationFailed: false, ShouldQuit: false}, session.Session{Authenticated: false}
	}

	if authenticated {
		/// Next We Need to verify apple calendar credentials are there
		encryptedPassword, authenticated := verifyAppleCalendarCredentials(encryptionKey)

		if authenticated {
			fmt.Println("Authentication successful!\n")

			return CliReturn{
					AuthenticationFailed: false,
					ShouldQuit:           false,
				}, session.Session{
					Authenticated:                           true,
					SignInTime:                              session.GetCurrentTime(),
					AppleCalendarEmail:                      "", // You can set this if needed
					AppCalendarAppSpecificPasswordEncrypted: encryptedPassword,
					EncryptionKey:                           encryptionKey,
				}

		} else {
			fmt.Println("Apple Calendar credentials verification failed.\n")
			return CliReturn{AuthenticationFailed: true, ShouldQuit: true}, session.Session{Authenticated: false}
		}
	} else {
		fmt.Println("Authentication failed.\n")
		return CliReturn{AuthenticationFailed: true, ShouldQuit: false}, session.Session{Authenticated: false}
	}
}

// / Function to verify Apple Calendar credentials
func verifyAppleCalendarCredentials(encryptionKey []byte) (string, bool) {

	/// Check if user has a apple calendar credentials stored
	authenticated, encryptedPassword, err := auth.DoesUserHaveAppleCalendarCredentials(encryptionKey)
	if err != nil {
		fmt.Printf("Error checking Apple Calendar credentials: %v\n", err)
		return "", false
	}

	/// If we are already authenticated, return true
	if authenticated {
		return encryptedPassword, true
	}

	res := promptNoAppleCalendarCredentialsFound()
	if !res {
		return "", false
	}

	/// Prompt user to enter Apple Calendar credentials
	email, err := emailPrompt()
	if err != nil {
		fmt.Printf("Error getting email: %v\n", err)
		return "", false
	}

	/// Get A Password
	password, err := passwordPrompt()
	if err != nil {
		fmt.Printf("Error getting password: %v\n", err)
		return "", false
	}

	/// Store the credentials
	encryptedPassword, err = auth.StoreAppleCalendarCredentials(encryptionKey, email, password)
	if err != nil {
		fmt.Printf("Error storing Apple Calendar credentials: %v\n", err)
		return "", false
	}

	return encryptedPassword, true
}

func handleAuth(result string) bool {
	/// Handle what the user selects
	switch result {
	/// If Sign in
	case "Sign in":
		return signIn()
	case "Create password":
		return createPassword()
	case "Clear Apple Calendar Credentials":
		return clearAppleCalendarCredentials()
	case "Quit":
		return false
	default:
		return false
	}
}

func clearAppleCalendarCredentials() bool {
	/// Confirm with the user
	prompt := promptui.Prompt{
		Label:     "Are you sure you want to clear Apple Calendar credentials? (y/n)",
		IsConfirm: true,
	}

	result, err := prompt.Run()
	if err != nil {
		fmt.Printf("Prompt failed: %v\n", err)
		return false
	}

	if result != "y" && result != "Y" {
		fmt.Println("Operation cancelled.")
		return false
	}

	/// Call the auth function to remove credentials
	err = auth.RemoveAppleCalendarCredentials()
	if err != nil {
		fmt.Printf("Error removing Apple Calendar credentials: %v\n", err)
		return false
	}

	fmt.Println("Apple Calendar credentials cleared successfully.")
	return true
}

func signIn() bool {
	password, err := passwordPrompt()
	if err != nil {
		fmt.Printf("Error getting password: %v\n", err)
		return false
	}
	verified, err := auth.CheckPassword(password)

	if err != nil {
		fmt.Printf("Error checking password: %v\n", err)
		return false
	}

	if verified {
		fmt.Println("Password is correct!")
		return true
	} else {
		fmt.Println("Incorrect password.")
		return false
	}
}

func createPassword() bool {
	password, err := passwordPrompt()
	if err != nil {
		fmt.Printf("Error getting password: %v\n", err)
		return false
	}
	err = auth.CreatePassword(password)
	if err != nil {
		fmt.Printf("Error creating password: %v\n", err)
		return false
	}
	return true
}

// / Email Prompt
func emailPrompt() (string, error) {
	prompt := promptui.Prompt{
		Label: "Enter iCloud Email",
	}
	email, err := prompt.Run()
	if err != nil {
		fmt.Printf("Prompt failed: %v\n", err)
		return "", err
	}
	fmt.Println("Email entered:", email)
	return email, nil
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
	return password, nil
}

func promptNoAppleCalendarCredentialsFound() bool {
	prompt := promptui.Prompt{
		Label:     "No Apple Calendar credentials found. Would you like to add them now? (y/n)",
		IsConfirm: true,
	}

	result, err := prompt.Run()
	if err != nil {
		fmt.Printf("Prompt failed: %v\n", err)
		return false
	}

	if result != "y" && result != "Y" {
		fmt.Println("Apple Calendar credentials are required to proceed.")
		return false
	}

	return true
}
