package ui

import (
	"fmt"

	"github.com/skip2/go-qrcode"
)

// PrintQR prints a QR code to the terminal
func PrintQR(text string, small bool) error {
	// Generate ASCII art QR code using ToString
	str, err := qrcode.New(text, qrcode.Medium)
	if err != nil {
		return err
	}

	// Print to terminal
	fmt.Println(str.ToSmallString(false))
	return nil
}
