package main

import "log"

func CheckValid(v Validatable) error {
	err := v.Validate()
	if err != nil {
		log.Printf("Validation error: %v", err)
		return err
	}
	log.Println("Validation successful")
	return nil
}
