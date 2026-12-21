package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github/johnelipse/orderflow/config"
	"github/johnelipse/orderflow/initiallizers"

	"gorm.io/gorm"
)

func main() {
	// Load your existing configuration.
	con , err := config.Load()

	if err != nil {
		fmt.Println("Failed to load the env file")
	}

	// Connect to PostgreSQL.
	initiallizers.ConnectionFunction(con)

	db := initiallizers.DB

	reader := bufio.NewReader(os.Stdin)

	fmt.Println("\n====================================")
	fmt.Println("       ORDERFLOW DATABASE RESET")
	fmt.Println("====================================")

	fmt.Println("1. Delete all data (keep tables and migrations)")
	fmt.Println("2. Delete everything (tables and migrations)")
	fmt.Println("3. Cancel")

	fmt.Print("\nChoose an option: ")

	choice, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Failed to read input:", err)
		return
	}

	switch strings.TrimSpace(choice) {

	case "1":
		fmt.Println("\nWARNING: This will delete all records from your application tables.")

		fmt.Print("Type YES to continue: ")

		confirm, _ := reader.ReadString('\n')

		if strings.TrimSpace(confirm) == "YES" {
			deleteData(db)
		} else {
			fmt.Println("Operation cancelled.")
		}

	case "2":
		fmt.Println("\nDANGER: This will permanently drop all tables in the public schema, including migration history.")

		fmt.Print("Type YES to continue: ")

		confirm, _ := reader.ReadString('\n')

		if strings.TrimSpace(confirm) == "YES" {
			deleteEverything(db)
		} else {
			fmt.Println("Operation cancelled.")
		}

	default:
		fmt.Println("Operation cancelled.")
	}
}

// Automatically retrieve all tables from PostgreSQL.
func getAllTables(db *gorm.DB) ([]string, error) {

	var tables []string

	err := db.Raw(`
		SELECT tablename
		FROM pg_tables
		WHERE schemaname = 'public'
		ORDER BY tablename
	`).Scan(&tables).Error

	return tables, err
}

// Delete all records but preserve tables and migration history.
func deleteData(db *gorm.DB) {

	tables, err := getAllTables(db)

	if err != nil {
		fmt.Println("Failed to retrieve tables:", err)
		return
	}

	if len(tables) == 0 {
		fmt.Println("No tables found.")
		return
	}

	fmt.Println("\nTables discovered:")

	for _, table := range tables {
		fmt.Println("-", table)
	}

	err = db.Transaction(func(tx *gorm.DB) error {

		for _, table := range tables {

			query := `TRUNCATE TABLE "public"."` +
				strings.ReplaceAll(table, `"`, `""`) +
				`" CASCADE`

			if err := tx.Exec(query).Error; err != nil {
				return err
			}

			fmt.Println("Cleared:", table)
		}

		return nil
	})

	if err != nil {
		fmt.Println("\nFailed to delete data:", err)
		return
	}

	fmt.Println("\nAll application data deleted successfully! ✅✅")
	fmt.Println("Tables and migration history have been preserved.")
}

// Drop all tables, including migration history.
func deleteEverything(db *gorm.DB) {

	tables, err := getAllTables(db)

	if err != nil {
		fmt.Println("Failed to retrieve tables:", err)
		return
	}

	if len(tables) == 0 {
		fmt.Println("No tables found.")
		return
	}

	fmt.Println("\nTables to be dropped:")

	for _, table := range tables {
		fmt.Println("-", table)
	}

	err = db.Transaction(func(tx *gorm.DB) error {

		for _, table := range tables {

			query := `DROP TABLE IF EXISTS "public"."` +
				strings.ReplaceAll(table, `"`, `""`) +
				`" CASCADE`

			if err := tx.Exec(query).Error; err != nil {
				return err
			}

			fmt.Println("Dropped:", table)
		}

		return nil
	})

	if err != nil {
		fmt.Println("\nDatabase reset failed:", err)
		return
	}

	fmt.Println("\nDatabase completely reset! ✅✅")
	fmt.Println("All discovered tables have been dropped.")
	fmt.Println("You can now run your migrations again.")
}
