package main

import (
	"fmt"
	"os"
)

func main() {

	// hardcoded,insecure
	// dbPassword := "SuperSecret123!"
	// dbUser := "admin"
	// dbURL := "postgres://admin:SuperSecret123!@localhost:5432/mydb"

	// fmt.Println("DB User:", dbUser)
	// fmt.Println("DB URL:", dbURL)
	// fmt.Println("DB Password:", dbPassword)

	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		fmt.Println("DB_URL not set")
		return
	}

	dbUser := os.Getenv("DB_USER")
	if dbUser == "" {
		fmt.Println("DB_USER not set")
		return
	}

	dbPassword := os.Getenv("DB_PASSWORD")
	if dbPassword == "" {
		fmt.Println("DB_PASSWORD not set")
		return
	}

	fmt.Println("Database User:", dbUser)
	fmt.Println("Database URL:", dbURL)
	fmt.Println("Database Password:", dbPassword)
}
