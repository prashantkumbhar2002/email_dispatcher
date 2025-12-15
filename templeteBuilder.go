package main

import (
	"fmt"
	"html/template"
	"bytes"
)

func BuildEmailTemplate(templatePath string, data any) (string, error) {
	tmpl, err := template.ParseFiles(templatePath)
	if err != nil {
		fmt.Printf("Error parsing template: %v\n", err)
		return "", err
	}
	var buf bytes.Buffer
	err = tmpl.Execute(&buf, data)
	if err != nil {
		fmt.Printf("Error executing template: %v\n", err)
		return "", err
	}
	return buf.String(), nil
}