package main

import (
	"bufio"
	"fmt"
	"log/slog"
	"os"
	"strings"

	"kvdatabase/internal/database"
	"kvdatabase/internal/database/compute"
	"kvdatabase/internal/database/storage"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("Insert commands (SET, GET, DEL)")

	cmp := compute.NewCompute()
	strg := storage.NewStorage()
	db, err := database.New(cmp, strg)
	if err != nil {
		slog.Error(err.Error())
		os.Exit(1)
	}

	for {
		if !scanner.Scan() {
			slog.Error("Error scanning stdin")
			fmt.Println("\nExit")
			break
		}

		queryStr := scanner.Text()
		if strings.TrimSpace(queryStr) == "exit" {
			fmt.Println("Exit")
			break
		}

		value, err := db.HandleQuery(queryStr)
		if err != nil {
			slog.Error(err.Error())

			fmt.Println(err.Error())
		}

		fmt.Println(value)

	}

}
