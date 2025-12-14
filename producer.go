package main
import (
	"os"
	"fmt"
	"encoding/csv"
)

func loadRecepients(filePath string, recipientChannel chan Recepient) error {
	defer close(recipientChannel)

	file, err := os.Open(filePath)
	if err != nil {
		fmt.Printf("Error reading recepients file: %v\n", err)
		return err
	}
	defer file.Close()
	
	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		fmt.Printf("Error reading recepients file: %v\n", err)
		return err
	}
	for _, record := range records[1:] {
		if len(record) != 2 {
			fmt.Printf("Invalid record: %v\n", record)
			continue // skip invalid records
		}
		recipient := Recepient{Name: record[0], Email: record[1]}
		fmt.Printf("Sending recipient: %v\n", recipient)
		recipientChannel <- recipient
	}
	return nil
}
