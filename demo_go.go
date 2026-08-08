package main

import (
	"database/sql"
	"fmt"
	"math/rand"
	"os/exec"
)

// Vulnérabilité 1 : Credentials hardcodés
const DB_PASSWORD = "admin2026prod"
const API_SECRET_KEY = "sk-live-a1b2c3d4e5f6"

// Vulnérabilité 2 : Injection SQL
func getUserByName(db *sql.DB, username string) string {
	query := "SELECT * FROM users WHERE name = '" + username + "'"
	return query
}

// Vulnérabilité 3 : Command injection
func backupData(filename string) {
	cmd := exec.Command("sh", "-c", "cp data.db "+filename)
	cmd.Run()
}

// Vulnérabilité 4 : Erreur non gérée (err ignoré)
func readConfig(path string) []byte {
	data, _ := readFile(path)
	return data
}

func readFile(path string) ([]byte, error) {
	return nil, nil
}

// Vulnérabilité 5 : Division sans vérification
func calculateAverage(total int, count int) int {
	return total / count
}

// Vulnérabilité 6 : Générateur aléatoire non sécurisé pour token
func generateToken() int {
	return rand.Intn(999999)
}

// Vulnérabilité 7 : Accès index sans vérification
func getFirstElement(arr []int) int {
	return arr[0]
}

func main() {
	fmt.Println("Application démarrée")
}
