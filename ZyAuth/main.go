package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("==========================================================================================================================================")
	fmt.Println("ZyAuth")
	fmt.Println("Authentication System")
	fmt.Println("Version 1.0.0")
	fmt.Println("==========================================================================================================================================")
	var choice int
	//  ========== Database ==========

	//  ========== Manager Account ==========

	//  Personal Information
	var managerFirstName string = "manager"
	var managerLastName string = "man1"
	var managerGender string = "Male"
	var managerAge int = 25
	var managerID int = 1001

	//  Login Information
	var managerUsername string = "manager"
	var managerEmail string = "manager@example.com"
	var managerPassword string = "manager123!"

	//  Account Information
	var managerRole string = "Manager"
	var managerActive bool = true

	//  ========== Admin Account1 ==========

	//  Personal Information
	var admin1FirstName string = "admin1"
	var admin1LastName string = "admin1"
	var admin1Gender string = "Male"
	var admin1Age int = 20
	var admin1ID int = 1002

	//  Login Information
	var admin1Username string = "admin1"
	var admin1Email string = "admin1@example.com"
	var admin1Password string = "admin123!"

	//  Account Information
	var admin1Role string = "Admin"
	var admin1Active bool = true

	//  ========== Admin Account2 ==========

	//  Personal Information

	var admin2FirstName string = "admin2"
	var admin2LastName string = "admin2"
	var admin2Gender string = "Male"
	var admin2Age int = 22
	var admin2ID int = 1003

	//  Login Information
	var admin2Username string = "admin2"
	var admin2Email string = "admin2@example.com"
	var admin2Password string = "admin123!"

	//  Account Information
	var admin2Role string = "Admin"
	var admin2Active bool = true

	//  ========== User Account ==========

	//  Personal Information
	var userFirstName string = "user"
	var userLastName string = "user"
	var userGender string = "Male"
	var userAge int = 20
	var userID int = 1004

	//  Login Information
	var userUsername string = "user"
	var userEmail string = "user@example.com"
	var userPassword string = "user123!"

	//  Account Information
	var userRole string = "User"
	var userActive bool = false

	//  ========== New Account Database AI Help ==========

	var newFirstName, newLastName, newGender string
	var newUsername, newEmail, newPassword string
	var newRole string = "User"
	var newAge, newID int
	var newActive, newAccountExists bool

	//  ========== User ID Counter AI Help ==========

	var nextID int = 1005

	//  ========== Automatic Login AI Help ==========
	var autoLogin bool = false

	for {
		if autoLogin == true {
			choice = 2
		} else {
			fmt.Println("========== Menu ==========")
			fmt.Println("==========================================================================================================================================")
			fmt.Println("[1] Create New Account")
			fmt.Println("[2] Login")
			fmt.Println("[3] Exit")
			fmt.Print("Select an option:")
			if !scanner.Scan() {
				return
			}

			value, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))

			if err != nil {
				fmt.Println("Invalid option")
				continue
			}

			choice = value
		}
		switch choice {
		case 1:
			fmt.Println("==========================================================================================================================================")
			fmt.Println("========== Create New Account ==========")
			fmt.Println("==========================================================================================================================================")
			//  Registration Variables
			var firstName, lastName, gender, username, email, password, confirmPassword string
			var age int

			//  Personal Information
			fmt.Println("----- Personal Information -----")
			for {
				fmt.Print("First Name: ")
				if !scanner.Scan() {
					return
				}
				firstName = strings.TrimSpace(scanner.Text())
				if firstName != "" {
					break
				}
				fmt.Println("First name cannot be empty!")
			}

			for {
				fmt.Print("Last Name: ")
				if !scanner.Scan() {
					return
				}
				lastName = strings.TrimSpace(scanner.Text())
				if lastName != "" {
					break
				}
				fmt.Println("Last name cannot be empty!")
			}

			for {
				fmt.Print("Age: ")
				if !scanner.Scan() {
					return
				}
				ageValue, ageErr := strconv.Atoi(strings.TrimSpace(scanner.Text()))
				if ageErr != nil || ageValue < 0 {
					fmt.Println("Invalid age!")
					continue
				}
				age = ageValue
				break
			}

			fmt.Print("Gender: ")
			if !scanner.Scan() {
				return
			}
			gender = strings.TrimSpace(scanner.Text())

			//  Login Information
			fmt.Println("==========================================================================================================================================")
			fmt.Println("----- Login Information -----")
			fmt.Print("Username: ")
			if !scanner.Scan() {
				return
			}
			username = strings.TrimSpace(scanner.Text())
			fmt.Print("Email: ")
			if !scanner.Scan() {
				return
			}
			email = strings.TrimSpace(scanner.Text())
			fmt.Print("Password: ")
			if !scanner.Scan() {
				return
			}
			password = scanner.Text()
			fmt.Print("Confirm Password: ")
			if !scanner.Scan() {
				return
			}
			confirmPassword = scanner.Text()

			//  ========== Account Verification ==========

			fmt.Println("==========================================================================================================================================")
			if username == "" {
				fmt.Println("Registration Failed!")
				fmt.Println("Username cannot be empty!")

			} else if username == managerUsername ||
				username == admin1Username ||
				username == admin2Username ||
				username == userUsername ||
				(newAccountExists && username == newUsername) {

				fmt.Println("Registration Failed!")
				fmt.Println("Username already exists!")

			} else if password == "" || confirmPassword == "" {
				fmt.Println("========== Registration Failed ==========")
				fmt.Println("Password cannot be empty!")
			} else if password != confirmPassword {
				fmt.Println("========== Registration Failed ==========")
				fmt.Println("Passwords do not match!")
			} else {

				// Save New Account Information

				newFirstName = firstName
				newLastName = lastName
				newGender = gender
				newAge = age
				newUsername = username
				newEmail = email
				newPassword = password
				newID = nextID
				nextID++
				newActive = true
				newAccountExists = true

				fmt.Println("========== Registration Successful ==========")
				fmt.Println("Your account has been created successfully!")
				fmt.Printf("Welcome, %s %s\n", newFirstName, newLastName)
				fmt.Printf("Your User ID: %d\n", newID)
				fmt.Printf("Your Role: %s\n", newRole)
				fmt.Println("Account Status: Active")
				autoLogin = true
				continue
			}
			fmt.Println("==========================================================================================================================================")
			if !backToMenu(scanner) {
				return
			}
		case 2:
			fmt.Println("==========================================================================================================================================")
			fmt.Println("========== Login ==========")
			fmt.Println("==========================================================================================================================================")

			//  ========== Login Input ==========
			var username, email, password string

			// Profile Variables
			var profileFirstName, profileLastName, profileGender, profileUsername, profileEmail, profileRole string
			var profileID, profileAge int
			var profileActive, loginSuccess bool
			if autoLogin == false {
				fmt.Print("Username: ")
				if !scanner.Scan() {
					return
				}
				username = strings.TrimSpace(scanner.Text())

				fmt.Print("Email: ")
				if !scanner.Scan() {
					return
				}
				email = strings.TrimSpace(scanner.Text())

				fmt.Print("Password: ")
				if !scanner.Scan() {
					return
				}
				password = scanner.Text()
			}
			// ========== Login Verification ==========

			if autoLogin == true && newAccountExists {
				profileFirstName = newFirstName
				profileLastName = newLastName
				profileGender = newGender
				profileUsername = newUsername
				profileEmail = newEmail
				profileRole = newRole
				profileID = newID
				profileAge = newAge
				profileActive = newActive
				loginSuccess = true
				autoLogin = false
			} else if username == managerUsername &&
				email == managerEmail &&
				password == managerPassword {

				profileFirstName = managerFirstName
				profileLastName = managerLastName
				profileGender = managerGender
				profileUsername = managerUsername
				profileEmail = managerEmail
				profileRole = managerRole
				profileID = managerID
				profileAge = managerAge
				profileActive = managerActive
				loginSuccess = true

			} else if username == admin1Username &&
				email == admin1Email &&
				password == admin1Password {

				profileFirstName = admin1FirstName
				profileLastName = admin1LastName
				profileGender = admin1Gender
				profileUsername = admin1Username
				profileEmail = admin1Email
				profileRole = admin1Role
				profileID = admin1ID
				profileAge = admin1Age
				profileActive = admin1Active
				loginSuccess = true

			} else if username == admin2Username &&
				email == admin2Email &&
				password == admin2Password {

				profileFirstName = admin2FirstName
				profileLastName = admin2LastName
				profileGender = admin2Gender
				profileUsername = admin2Username
				profileEmail = admin2Email
				profileRole = admin2Role
				profileID = admin2ID
				profileAge = admin2Age
				profileActive = admin2Active
				loginSuccess = true

			} else if username == userUsername &&
				email == userEmail &&
				password == userPassword {

				profileFirstName = userFirstName
				profileLastName = userLastName
				profileGender = userGender
				profileUsername = userUsername
				profileEmail = userEmail
				profileRole = userRole
				profileID = userID
				profileAge = userAge
				profileActive = userActive
				loginSuccess = true
			} else if newAccountExists &&
				username == newUsername &&
				email == newEmail &&
				password == newPassword {

				profileFirstName = newFirstName
				profileLastName = newLastName
				profileGender = newGender
				profileUsername = newUsername
				profileEmail = newEmail
				profileRole = newRole
				profileID = newID
				profileAge = newAge
				profileActive = newActive
				loginSuccess = true
			}

			// ========== Account Verification ==========

			if loginSuccess == false {

				fmt.Println("==========================================================================================================================================")
				fmt.Println("Login Failed!")
				fmt.Println("Invalid username, email or password.")
			} else if profileActive == false {
				fmt.Println("==========================================================================================================================================")
				fmt.Println("Login Failed!")
				fmt.Println("Your account is not active.")
			} else {
				fmt.Println("==========================================================================================================================================")
				fmt.Println("Login Successful!")
				fmt.Printf("Welcome, %s\n", profileFirstName)
				fmt.Printf("You are logged in as %s.\n", profileRole)

				//  ========== Profile Menu ==========
				var profileChoice int
				for {
					fmt.Println("==========================================================================================================================================")
					fmt.Println("[1] Profile")
					fmt.Println("[2] Logout")
					fmt.Println("[3] Exit")
					fmt.Print("Select an option: ")
					if !scanner.Scan() {
						return
					}

					profileValue, profileErr := strconv.Atoi(strings.TrimSpace(scanner.Text()))

					if profileErr != nil {
						fmt.Println("Invalid option!")
						continue
					}

					profileChoice = profileValue
					fmt.Println("==========================================================================================================================================")

					switch profileChoice {

					case 1:
						fmt.Println("========== Profile ==========")
						fmt.Println("==========================================================================================================================================")

						fmt.Printf("ID: %d\n", profileID)
						fmt.Printf("First Name: %s\n", profileFirstName)
						fmt.Printf("Last Name: %s\n", profileLastName)
						fmt.Printf("Age: %d\n", profileAge)
						fmt.Printf("Gender: %s\n", profileGender)
						fmt.Printf("Username: %s\n", profileUsername)
						fmt.Printf("Email: %s\n", profileEmail)
						fmt.Printf("Role: %s\n", profileRole)

						if profileActive {
							fmt.Println("Account Status: Active")
						} else {
							fmt.Println("Account Status: Not Active")
						}

						fmt.Println("==========================================================================================================================================")
						fmt.Println("Press Enter to go back...")
						if !scanner.Scan() {
							return
						}

					case 2:
						fmt.Println("Logout Successful!")
						fmt.Println("==========================================================================================================================================")

					case 3:
						fmt.Println("Goodbye!")
						fmt.Println("==========================================================================================================================================")
						return

					default:
						fmt.Println("Invalid option!")
						fmt.Println("Press Enter to continue...")
						if !scanner.Scan() {
							return
						}
					}

					if profileChoice == 2 {
						break
					}
				}
			}
			if !backToMenu(scanner) {
				return
			}
		case 3:
			fmt.Println("==========================================================================================================================================")
			fmt.Println("GoodBye!")
			fmt.Println("==========================================================================================================================================")
			return
		default:
			fmt.Println("==========================================================================================================================================")
			fmt.Println("Invalid option!")
			fmt.Println("Please select a valid option (1-3).")
			fmt.Println("Press Enter to return to the menu...")
			if !scanner.Scan() {
				return
			}

		}
	}
}

// AI-assisted function for navigating back to the menu
func backToMenu(scanner *bufio.Scanner) bool {
	for {
		fmt.Println("========================================")
		fmt.Println("[0] Back to Menu")
		fmt.Print("Select an option: ")

		if !scanner.Scan() {
			return false
		}

		back := strings.TrimSpace(scanner.Text())

		if back == "0" {
			return true
		}

		fmt.Println("Invalid option!")
		fmt.Println("Press Enter to continue...")

		if !scanner.Scan() {
			return false
		}
	}
}
