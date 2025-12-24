# ✨ emojicaptcha ✨

A simple, fast, and fun Go library to generate emoji-based captchas! 🛡️

## 📦 Installation

```bash
go get github.com/trampaw/EmojiCaptcha
```

## 🚀 Usage

The primary way to generate a captcha is by using the `emojicaptcha.GetCaptcha()` function. This function returns a `Captcha` struct with the following fields:

*   `Image`: A `*bytes.Buffer` containing the raw PNG image data. You can save this to a file or serve it directly in a web application.
*   `Solution`: A string representing the correct emoji character that the user should identify.
*   `Options`: A slice of emoji characters (strings) that are presented to the user as choices, including the solution.

In a typical application, you would:
1.  Display the `Image` to the user.
2.  Present the `Options` (e.g., as clickable buttons or a dropdown).
3.  The user selects an emoji.
4.  Your application compares the user's selection with the `Solution` to verify the captcha.

**Example 1.1: Basic Captcha Generation**

```go
package main

import (
	"fmt"
	"os"
	
	"github.com/trampaw/EmojiCaptcha"
)

func main() {
	// Generate a captcha
	captcha, err := emojicaptcha.GetCaptcha("", 6)
	if err != nil {
		fmt.Printf("Error generating captcha: %v\n", err)
		return
	}

	// The solution emoji
	fmt.Printf("Solution: %s\n", captcha.Solution)

	// The list of emoji options
	fmt.Printf("Options: %v\n", captcha.Options)

	// Save the captcha image
	err = os.WriteFile("captcha_image.png", captcha.Image.Bytes(), 0644)
	if err != nil {
		fmt.Printf("Error saving image: %v\n", err)
		return
	}
	fmt.Println("Captcha image saved to captcha_image.png")
}
```

## ⚙️ Advanced Usage

You can customize the captcha generation with additional parameters.

**Example 2.1: Customizing Number of Emoji Options**

You can specify the number of emoji options (variants) to display.

```go
package main

import (
	"fmt"
	"os"
	
	"github.com/trampaw/EmojiCaptcha"
)

func main() {
	// Get 8 emoji options
	captcha, err := emojicaptcha.GetCaptcha("", 8)
	if err != nil {
		fmt.Printf("Error generating captcha: %v\n", err)
		return
	}
	
	fmt.Printf("Solution: %s\n", captcha.Solution)
	fmt.Printf("Options (8): %v\n", captcha.Options)

	// Save the image
	err = os.WriteFile("captcha_image_8_options.png", captcha.Image.Bytes(), 0644)
	if err != nil {
		fmt.Printf("Error saving image: %v\n", err)
		return
	}
	fmt.Println("Captcha image with 8 options saved to captcha_image_8_options.png")
}
```

**Example 2.2: Using a Custom Background Image**

You can provide a path to your own background image.

```go
package main

import (
	"fmt"
	"os"
	
	"github.com/trampaw/EmojiCaptcha"
)

func main() {
	// Ensure you have a background image, e.g., "my_background.png"
	customBgPath := "path/to/your/custom_background.png"

	captcha, err := emojicaptcha.GetCaptcha(customBgPath, 6)
	if err != nil {
		fmt.Printf("Error generating captcha: %v\n", err)
		return
	}
	
	fmt.Printf("Custom BG - Solution: %s\n", captcha.Solution)
	
	err = os.WriteFile("custom_bg_captcha.png", captcha.Image.Bytes(), 0644)
	if err != nil {
		fmt.Printf("Error saving image: %v\n", err)
		return
	}
	fmt.Println("Captcha with custom background saved to custom_bg_captcha.png")
}
```

**Example 2.3: Using `EmojiCaptcha` Instance (Reusable Configuration)**

You can create an instance of `EmojiCaptcha` and call its `Generate()` method. This is useful if you want to reuse an instance with a specific configuration (e.g., a custom background) multiple times.

```go
package main

import (
	"fmt"
	"os"
	
	"github.com/trampaw/EmojiCaptcha"
)

func main() {
	// Instantiate the struct (optionally with a custom background)
	// For a custom background:
	// ec := emojicaptcha.New("path/to/your/custom_background.png")
	ec := emojicaptcha.New("") // Uses default background

	// Generate captcha using the instance
	captcha, err := ec.Generate(5)
	if err != nil {
		fmt.Printf("Error generating captcha: %v\n", err)
		return
	}

	fmt.Printf("Instance - Solution: %s\n", captcha.Solution)
	fmt.Printf("Instance - Options (5): %v\n", captcha.Options)

	// Save the image
	err = os.WriteFile("instance_captcha.png", captcha.Image.Bytes(), 0644)
	if err != nil {
		fmt.Printf("Error saving image: %v\n", err)
		return
	}
	fmt.Println("Instance-generated captcha saved to instance_captcha.png")
}
```

## 🧪 Running Tests

To run the unit tests for this project, navigate to the root directory of the project in your terminal and execute the following command:

```bash
go test -v
```

This command will run all tests in the package.

## 🤝 Contributing

Contributions are welcome! If you have ideas for improvements or find any issues, please open an issue or submit a pull request on the [GitHub repository](https://github.com/trampaw/EmojiCaptcha).

## 🙏 Credits

-   Original Python version by [Jigar Varma](https://github.com/JigarVarma2005)
-   [Abir Hasan](https://github.com/AbirHasan2005)
-   Go port by Devin
