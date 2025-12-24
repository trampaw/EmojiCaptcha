package emojicaptcha

import (
	"bytes"
	"image"
	"image/draw"
	"image/png"
	"math/rand"
	"os"
	"path/filepath"
	"time"
)

var (
	dataDir               string
	defaultBackgroundPath string
)

func init() {
	dataDir = getDataDir()
	defaultBackgroundPath = filepath.Join(dataDir, "img", "background.png")
	rand.Seed(time.Now().UnixNano())
}

func getDataDir() string {
	wd, err := os.Getwd()
	if err != nil {
		return "."
	}
	
	if _, err := os.Stat(filepath.Join(wd, "emojicaptcha", "img")); err == nil {
		return filepath.Join(wd, "emojicaptcha")
	}
	
	if _, err := os.Stat(filepath.Join(wd, "img")); err == nil {
		return wd
	}
	
	parent := filepath.Dir(wd)
	if _, err := os.Stat(filepath.Join(parent, "emojicaptcha", "img")); err == nil {
		return filepath.Join(parent, "emojicaptcha")
	}
	
	return "."
}

type Captcha struct {
	Image    *bytes.Buffer
	Solution string
	Options  []string
}

type EmojiCaptcha struct {
	background string
}

func New(background string) *EmojiCaptcha {
	if background == "" {
		background = defaultBackgroundPath
	}
	return &EmojiCaptcha{
		background: background,
	}
}

func (ec *EmojiCaptcha) Generate(variantsCount int) (*Captcha, error) {
	return generateCaptchaImage(ec.background, variantsCount, dataDir)
}

func GetCaptcha(backgroundPath string, variantsCount int) (*Captcha, error) {
	if backgroundPath == "" {
		backgroundPath = defaultBackgroundPath
	}
	return generateCaptchaImage(backgroundPath, variantsCount, dataDir)
}

func generateCaptchaImage(backgroundPath string, variantsCount int, dataDir string) (*Captcha, error) {
	bgFile, err := os.Open(backgroundPath)
	if err != nil {
		return nil, err
	}
	defer bgFile.Close()

	bgImg, _, err := image.Decode(bgFile)
	if err != nil {
		return nil, err
	}

	if variantsCount <= 0 {
		variantsCount = 6
	}

	selectedEmojis := make([]string, variantsCount)
	for i := 0; i < variantsCount; i++ {
		selectedEmojis[i] = SupportedEmojis[rand.Intn(len(SupportedEmojis))]
	}

	answerEmoji := selectedEmojis[rand.Intn(len(selectedEmojis))]
	answerEmojiImagePath := filepath.Join(dataDir, EmojisFiles[answerEmoji])

	emojiFile, err := os.Open(answerEmojiImagePath)
	if err != nil {
		return nil, err
	}
	defer emojiFile.Close()

	emojiImg, _, err := image.Decode(emojiFile)
	if err != nil {
		return nil, err
	}

	bgBounds := bgImg.Bounds()
	emojiBounds := emojiImg.Bounds()

	result := image.NewRGBA(bgBounds)
	draw.Draw(result, bgBounds, bgImg, image.Point{}, draw.Src)

	offset := image.Point{
		X: (bgBounds.Dx() - emojiBounds.Dx()) / 2,
		Y: (bgBounds.Dy() - emojiBounds.Dy()) / 2,
	}
	draw.Draw(result, emojiBounds.Add(offset), emojiImg, image.Point{}, draw.Over)

	var buf bytes.Buffer
	err = png.Encode(&buf, result)
	if err != nil {
		return nil, err
	}

	return &Captcha{
		Image:    &buf,
		Solution: answerEmoji,
		Options:  selectedEmojis,
	}, nil
}
