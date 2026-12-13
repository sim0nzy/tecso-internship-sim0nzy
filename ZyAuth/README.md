ZyAuth V1.0.0

Learn by Building. 🐒🍌

A beginner-friendly Command-Line Interface (CLI) authentication system written in Go as part of my software engineering internship.

---

Table of Contents

- Overview
- Project Objectives
- Technologies Used
- Project Structure
- Features
- Account Registration
- Authentication
- Automatic Login
- User Profile
- Temporary Account Storage
- Application Flow
- Go Fundamentals Practiced
- Requirements and Usage
- Code Quality and Testing
- Debugging and Improvements
- Current Limitations
- Future Improvements
- AI Usage Disclosure
- Learning Outcomes

Overview

ZyAuth is an educational CLI authentication system designed to practice Go programming fundamentals by developing an interactive terminal application.

The application allows users to create accounts, log in, view their profiles, log out, and exit the program.

It includes predefined accounts, account status verification, automatic user ID assignment, automatic login after registration, and temporary account storage.

The main purpose of this project is to improve programming logic, problem-solving, debugging, and practical software development skills rather than build a production-ready authentication system.

Project Objectives

- Practice Go programming fundamentals.
- Understand authentication and registration logic.
- Work with variables and different data types.
- Implement conditional statements and logical operators.
- Build interactive terminal menus.
- Understand loops and switch statements.
- Understand variable scope and program state.
- Implement temporary account storage.
- Practice debugging and fixing logical errors.
- Improve terminal output formatting.
- Practice Git and GitHub workflows.

Technologies Used

Technology| Purpose
Go| Application development
Ubuntu Linux| Development environment
Visual Studio Code| Code editing and debugging
Git| Version control
GitHub| Source code management and review
Markdown| Project documentation

Project Structure

ZyAuth/
├── main.go
├── go.mod
└── README.md

File| Description
main.go| Main application logic and account information
go.mod| Go module configuration
README.md| Project documentation and usage instructions

The project intentionally uses a single Go source file to keep the application structure suitable for beginner-level development.

Features

Feature| Status
Interactive main menu| Implemented
Predefined accounts| Implemented
New account registration| Implemented
Empty password validation| Implemented
Password confirmation| Implemented
Login credential verification| Implemented
Account status verification| Implemented
Automatic user ID assignment| Implemented
Temporary account storage| Implemented
Automatic login after registration| Implemented
Manual login with newly registered account| Implemented
User profile display| Implemented
Logout| Implemented
Application exit| Implemented
Invalid menu option handling| Implemented
Permanent database storage| Not implemented

Main Menu

The application starts with an interactive terminal menu.

========================================
========== Menu ==========
========================================

[1] Create New Account
[2] Login
[3] Exit

Select an option:

Users can register a new account, access an existing account, or terminate the application.

Predefined Accounts

ZyAuth contains four predefined accounts for educational testing.

Account| User ID| Role| Status
Manager| 1001| Manager| Active
Admin 01| 1002| Admin| Active
Admin 02| 1003| Admin| Active
User| 1004| User| Inactive

Each account contains the following information:

- User ID
- First name
- Last name
- Age
- Gender
- Username
- Email address
- Password
- Account role
- Account status

Account roles are informational in the current version and do not provide different permission levels.

All account credentials are intended for educational testing only.

Account Registration

Users can create a new account by selecting the first option from the main menu.

The application requests the following information:
First Name:
Last Name:
Age:
Gender:
Username:
Email:
Password:
Confirm Password:

Registration Validation

Before creating an account, the application checks:

- Whether the password fields are empty.
- Whether the password and confirmation password match.

If validation fails, the application displays an appropriate error message.

Empty Password

========== Registration Failed ==========

Password cannot be empty!

Password Confirmation Failure

========== Registration Failed ==========

Passwords do not match!

Successful Registration

After successful registration, the application:

1. Stores the new account information in memory.
2. Assigns a unique ID for the current execution.
3. Assigns the default User role.
4. Activates the account.
5. Displays a registration success message.
6. Automatically logs the user into the newly created account.
7. Displays the account menu.

Example output:

========== Registration Successful ==========

Your account has been created successfully!
Welcome, Alex Smith!
Your User ID: 1005
Your Role: User
Account Status: Active

Automatic User ID Assignment

Predefined account identifiers range from 1001 to 1004.

New account identifiers start at 1005.

The application uses an integer variable as an ID counter.

var nextID int = 1005

After successful registration, the application assigns the current ID and increases the counter.

newID = nextID
nextID++

Example:

Successful Registration| Assigned ID
First registration| 1005
Second registration| 1006
Third registration| 1007
Fourth registration| 1008

The counter increases only after successful registration.

When the application restarts, the counter returns to 1005.

Authentication

The authentication system requires three matching credentials:

- Username
- Email address
- Password

The application compares the entered credentials with the predefined accounts and the latest newly registered account.

After finding a matching account, the application verifies its active status.

Authentication Logic

Credentials| Account Status| Result
Incorrect| Any status| Access denied
Correct| Inactive| Access denied
Correct| Active| Access granted

Successful Login

Login Successful!
Welcome, Alex!
You are logged in as User.

[1] Profile
[2] Logout
[3] Exit

Select an option:

Incorrect Credentials

Login Failed!
Invalid username, email or password.

[0] Back to Menu

Inactive Account

Login Failed!
Your account is not active.

[0] Back to Menu

Inactive accounts cannot access the account menu, even if their credentials are correct.

Automatic Login

ZyAuth supports automatic login immediately after successful account registration.

This feature is controlled using a boolean variable.

var autoLogin bool = false

After successful registration, automatic login is enabled.

autoLogin = true
continue

The application then:

1. Skips the main menu selection.
2. Automatically selects the login option.
3. Skips manual credential input.
4. Loads the newly registered account information.
5. Verifies the account status.
6. Displays the account menu.

After loading the account information, automatic login is disabled.

autoLogin = false

This prevents unintended automatic login after logout.

The existing login and account menu logic is reused instead of duplicating the entire account menu.

Account Menu

After successful authentication, users can access the following options:

========================================

[1] Profile
[2] Logout
[3] Exit

Select an option:

Option| Description
Profile| Displays account information
Logout| Ends the current session and returns to the main menu flow
Exit| Terminates the application

User Profile

The profile section displays the authenticated user's account information.

Example:

========== Profile ==========

ID: 1005
First Name: Alex
Last Name: Smith
Age: 22
Gender: Male
Username: Alex22
Email: alex@example.com
Role: User
Account Status: Active

========================================
Press Enter to go back...

Passwords are intentionally excluded from the profile output.
After viewing the profile, users can return to the account menu by pressing Enter.

Temporary Account Storage

ZyAuth uses ordinary Go variables to store newly registered account information in memory.

These variables are declared outside the main menu loop.

var newFirstName, newLastName, newGender string
var newUsername, newEmail, newPassword string
var newRole string = "User"

var newAge, newID int
var newActive, newAccountExists bool

Declaring these variables outside the loop allows the account information to remain available while navigating between registration, login, profile, and logout.

The application uses a boolean variable to determine whether a new account exists.

newAccountExists = true

Storage Behavior

- The latest registered account remains available during the current execution.
- Users can log out and manually log back into the newly registered account.
- Registering another account replaces the previous temporary account information.
- Account information is lost when the application terminates.
- Predefined accounts remain available because their information is defined in the source code.

This approach was intentionally selected to keep the implementation within the scope of the Go programming fundamentals currently being studied.

Application Flow

Start
  |
  v
Main Menu
  |
  +-- Create New Account
  |       |
  |       +-- Validation Failed
  |       |       |
  |       |       +-- Back to Main Menu
  |       |
  |       +-- Validation Successful
  |               |
  |               +-- Store Account Information
  |               |
  |               +-- Assign User ID
  |               |
  |               +-- Automatic Login
  |                       |
  |                       v
  |                   Account Menu
  |
  +-- Login
  |       |
  |       +-- Incorrect Credentials
  |       |       |
  |       |       +-- Access Denied
  |       |
  |       +-- Inactive Account
  |       |       |
  |       |       +-- Access Denied
  |       |
  |       +-- Successful Login
  |               |
  |               v
  |           Account Menu
  |
  +-- Exit
          |
          v
         End

Account Menu Flow

Account Menu
  |
  +-- Profile
  |       |
  |       +-- Display Account Information
  |       |
  |       +-- Return to Account Menu
  |
  +-- Logout
  |       |
  |       +-- Return to Main Menu Flow
  |
  +-- Exit
          |
          v
         End

Go Fundamentals Practiced

The following Go concepts were practiced during the development of ZyAuth:

Concept| Application
Variable declaration| Account information and program state
String data type| Names, usernames, emails, and passwords
Integer data type| Age, user ID, and menu selection
Boolean data type| Account status and login state
Zero values| Initial values of account variables
Variable assignment| Transferring account information
Variable scope| Maintaining temporary account data
fmt.Print| Displaying input prompts
fmt.Println| Displaying messages and menus
fmt.Printf| Formatting account information
fmt.Scanln| Receiving user input
if / else if / else| Validation and authentication
Logical operators| Combining authentication conditions
Comparison operators| Comparing credentials and menu options
for| Repeating interactive menus
switch / case| Handling menu selections
break| Exiting the account menu loop
continue| Controlling automatic login flow
return| Ending program execution
Increment operator| Increasing the user ID counter

The project demonstrates how fundamental programming concepts can be combined to create a larger interactive application.

Requirements

- Go installed on the system.
- A Go version compatible with the project's "go.mod" file.
- A terminal or command-line environment.

Check the installed Go version:

go version

The application uses the Go standard library and does not require external packages.

Installation and Usage

From the internship repository root, enter the project directory:

cd ZyAuth

Run the application:

go run .

Build the Application

On Linux, build the executable using:
go build -o /tmp/zyauth .

Run the compiled executable:

/tmp/zyauth

The executable is placed in a temporary directory to avoid adding generated binary files to the Git repository.

Code Quality and Verification

The following commands can be used to verify the project.

Code Formatting

go fmt ./...

Formats the Go source code according to standard Go formatting conventions.

Static Analysis

go vet ./...

Analyzes the source code and identifies certain suspicious constructs and potential programming mistakes.

Test Command

go test ./...

Runs the Go test command.

The current version does not contain dedicated automated unit test files. Therefore, this command provides a basic compilation check rather than a complete functional test suite.

Build Verification

go build -o /tmp/zyauth .

Verifies that the application can be compiled successfully.

Complete Verification Commands

go version
go fmt ./...
go vet ./...
go test ./...
go build -o /tmp/zyauth .

Manual Test Scenarios

The following scenarios describe the expected application behavior and can be used to verify functionality manually.

Test ID| Test Scenario| Expected Result
T01| Login with an active predefined account| Access granted
T02| Login with an incorrect username| Access denied
T03| Login with an incorrect email| Access denied
T04| Login with an incorrect password| Access denied
T05| Login with an inactive account| Access denied
T06| Register with an empty password| Registration rejected
T07| Register with different passwords| Registration rejected
T08| Register with matching non-empty passwords| Account created
T09| Create the first new account| ID 1005 assigned
T10| Create a second new account| ID 1006 assigned
T11| Complete successful registration| Automatic login
T12| Open the user profile| Account information displayed
T13| Select Logout| Return to main menu flow
T14| Manually access the latest registered account| Access granted
T15| Enter an unsupported menu option| Error message displayed
T16| Register another account| Previous temporary account replaced
T17| Restart the application| Temporary account data cleared
T18| Register after restarting| ID 1005 assigned
T19| Select Exit| Application terminates

These scenarios describe expected results and do not represent an automated test report.

Debugging and Improvements

During development, several logical issues were identified and addressed through debugging and iterative improvements.

1. Incorrect Account Status Verification

Problem:

Active accounts could incorrectly receive an inactive account error.

Solution:

Credential verification and account status verification were separated into distinct conditions.

2. Duplicate Login Messages

Problem:

Login success messages were displayed before the application completed account status verification.

This could result in duplicate or contradictory messages.

Solution:

Success messages were moved into the final successful authentication branch.

3. Duplicate Back-to-Menu Prompts

Problem:

The application could require users to select the back-to-menu option twice.

Solution:

Unnecessary calls to the back-to-menu helper were removed, leaving a shared call for the relevant login outcomes.

4. Missing Registration Feedback

Problem:

The initial registration system collected user information without providing a meaningful success or failure message.

Solution:

Password validation and registration feedback were added.

5. Missing Account Storage

Problem:

Newly registered account information was not available to the login system.

Solution:

Temporary variables were introduced outside the main menu loop to retain the latest registered account information.

6. Automatic User ID Assignment

Problem:

New accounts required an automatically assigned identifier.

Solution:

An integer counter was introduced, starting at 1005 and increasing after each successful registration.

7. Missing Login Support for Newly Registered Accounts

Problem:

The authentication system initially supported only predefined accounts.

Solution:
An additional authentication condition was implemented to support the latest newly registered account.

8. Automatic Login After Registration

Problem:

Users initially needed to return to the main menu and manually enter their credentials after registration.

Solution:

A boolean-controlled automatic login mechanism was implemented to reuse the existing authentication flow and account menu.

Current Limitations

ZyAuth V1.0.0 is an educational application and is not intended for production use.

Current limitations include:

- No permanent database storage.
- Only the latest newly registered account is retained.
- Temporary account information is lost after restarting.
- The user ID counter resets after restarting.
- Credentials are stored in plain text.
- Password input is visible in the terminal.
- Advanced password strength validation is not implemented.
- Email format validation is not implemented.
- Duplicate account validation is not implemented.
- Comprehensive input validation is not implemented.
- Role-based access control is not implemented.
- Dedicated automated unit tests are not implemented.

Only fictional test credentials should be used with this application.

These limitations are consistent with the project's educational scope and the programming concepts currently being studied.

Future Improvements

Potential improvements for future versions include:

- Supporting multiple dynamically registered accounts.
- Implementing structs, slices, and maps.
- Separating account data from application logic.
- Permanent account storage using files or a database.
- Secure password hashing.
- Hidden password input.
- Password strength validation.
- Email and username validation.
- Duplicate account prevention.
- Improved input error handling.
- Role-based access control.
- Separating application logic into smaller functions.
- Automated unit testing.
- Continuous integration for code quality verification.

Future improvements will be implemented as additional Go programming concepts are learned.

AI Usage Disclosure

AI assistance was used during the development of this project for:

- Understanding programming concepts.
- Reviewing application logic.
- Identifying and fixing bugs.
- Assisting with selected code sections.
- Implementing the back-to-menu helper function.
- Improving terminal output formatting.
- Preparing project documentation.

The project was developed through iterative implementation, code review, modification, and manual experimentation.

The implementation was intentionally kept within the scope of beginner-level Go concepts to prioritize learning and understanding.

Learning Outcomes

Developing ZyAuth helped me understand how individual programming concepts can be combined to build a larger interactive application.

Throughout this project, I practiced:

- Managing application state.
- Implementing authentication logic.
- Controlling program navigation.
- Working with temporary data storage.
- Handling account registration.
- Reusing existing application logic.
- Identifying and correcting logical errors.
- Improving terminal interaction.
- Documenting a software project.
- Preparing a project for GitHub code review.

This project represents a practical step toward developing more structured and advanced applications in Go.

Author

Simon (Sim0nZy)

Software Engineering Intern

Project: ZyAuth

Version: V1.0.0

Language: Go

Project Type: Educational CLI Application

---

ZyAuth — Learn by Building. 🐒🍌

