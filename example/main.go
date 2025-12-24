package main

import (
	"fmt"
	"os"

	"github.com/trampaw/EmojiCaptcha"
)

func main() {
	fmt.Println("=== EmojiCaptcha Go Example ===\n")

	fmt.Println("Example 1: Basic Captcha Generation")
	captcha1, err := emojicaptcha.GetCaptcha("", 6)
	if err != nil {
		fmt.Printf("Error generating captcha: %v\n", err)
		return
	}

	fmt.Printf("Solution: %s\n", captcha1.Solution)
	fmt.Printf("Options: %v\n", captcha1.Options)

	err = os.WriteFile("example_captcha.png", captcha1.Image.Bytes(), 0644)
	if err != nil {
		fmt.Printf("Error saving image: %v\n", err)
		return
	}
	fmt.Println("Example captcha image saved to example_captcha.png\n")

	fmt.Println("Example 2: Captcha with 8 Options")
	captcha2, err := emojicaptcha.GetCaptcha("", 8)
	if err != nil {
		fmt.Printf("Error generating captcha: %v\n", err)
		return
	}

	fmt.Printf("Solution: %s\n", captcha2.Solution)
	fmt.Printf("Options (8): %v\n", captcha2.Options)

	err = os.WriteFile("example_captcha_8_options.png", captcha2.Image.Bytes(), 0644)
	if err != nil {
		fmt.Printf("Error saving image: %v\n", err)
		return
	}
	fmt.Println("Captcha with 8 options saved to example_captcha_8_options.png\n")

	fmt.Println("Example 3: Using EmojiCaptcha Instance")
	ec := emojicaptcha.New("")
	captcha3, err := ec.Generate(5)
	if err != nil {
		fmt.Printf("Error generating captcha: %v\n", err)
		return
	}

	fmt.Printf("Instance - Solution: %s\n", captcha3.Solution)
	fmt.Printf("Instance - Options (5): %v\n", captcha3.Options)

	err = os.WriteFile("instance_captcha.png", captcha3.Image.Bytes(), 0644)
	if err != nil {
		fmt.Printf("Error saving image: %v\n", err)
		return
	}
	fmt.Println("Instance-generated captcha saved to instance_captcha.png")

	fmt.Println("\n=== All examples completed successfully! ===")
}
