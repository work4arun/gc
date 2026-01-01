package main

import (
	"fmt"
	"log"

	"github.com/rathinam/sgc/database"
	"github.com/rathinam/sgc/models"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	database.InitDB()
	database.SeedSuperAdmin()

	username := "admin"
	password := "@@M07ece007"

	var user models.User
	err := database.DB.QueryRow("SELECT id, username, password, role FROM users WHERE username = $1", username).Scan(&user.ID, &user.Username, &user.Password, &user.Role)

	if err != nil {
		log.Fatalf("User %s not found: %v", username, err)
	}

	fmt.Printf("User Found: %+v\n", user.Username)
	fmt.Printf("Stored Hash: %s\n", user.Password)

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		fmt.Printf("Login Failed: %v\n", err)

		// Generate new hash to see what it should be
		newHash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		fmt.Printf("Expected Hash for 'admin123': %s\n", newHash)

		fmt.Println("Attempting manual reset...")
		_, err = database.DB.Exec("UPDATE users SET password = ? WHERE id = ?", string(newHash), user.ID)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("Password Manually Reset via Script.")
	} else {
		fmt.Println("Login Successful! Credentials are valid.")
	}
}
