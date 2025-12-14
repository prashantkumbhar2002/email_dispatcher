package main

import (
	"fmt"
	"sync"
)

type Recepient struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}
const RECEPIENTS_FILE = "recepient.csv"

func main() {
	recipientChannel := make(chan Recepient)

	// wg := sync.WaitGroup{}
	// wg.Add(1)
	// go func(wg *sync.WaitGroup, recipientChannel chan Recepient) {
	// 	for recipient := range recipientChannel {
	// 		fmt.Printf("Received recipient: %v\n", recipient)
	// 	}
	// 	wg.Done()
	// }(&wg, recipientChannel)

	go func() {
		err := loadRecepients(RECEPIENTS_FILE, recipientChannel)
		if err != nil {
			fmt.Printf("Error getting recepients: %v\n", err)
			return
		}
	}()

	// wg.Wait()

	var wg sync.WaitGroup
	for i := range 10 {
		wg.Add(1)
		go receiverWorker(i, recipientChannel, &wg)
	}
	wg.Wait()
	// close(recipientChannel)
}