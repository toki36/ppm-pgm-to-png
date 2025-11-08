package main

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"

	_ "github.com/lmittmann/ppm"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go <input.ppm> ")
		os.Exit(1)
	} else if len(os.Args) > 31 {
		fmt.Println("Too many arguments")
		os.Exit(1)
	}

	inputFile := os.Args[1]
	outputFile := removeExtension(inputFile) + ".png"

	file, err := os.Open(inputFile)
	if err != nil {
		fmt.Printf("エラー: 入力ファイルを開けません: %v\n", err)
		os.Exit(1)
	}

	defer file.Close()

	img, format, err := image.Decode(file)
	if err != nil {
		fmt.Printf("エラー: 画像をデコードできません: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("入力画像フォーマット: %s\n", format)

	err = os.Mkdir("converted_images", 0755)
	if err != nil && !os.IsExist(err) {
		fmt.Printf("エラー: ディレクトリを作成できません: %v\n", err)
		os.Exit(1)
	}

	err = os.Chdir("converted_images")
	if err != nil {
		fmt.Printf("エラー: ディレクトリを変更できません: %v\n", err)
		os.Exit(1)
	}

	outFile, err := os.Create(outputFile)
	if err != nil {
		fmt.Printf("エラー: 出力ファイルを作成できません: %v\n", err)
		os.Exit(1)
	}

	defer outFile.Close()

	err = png.Encode(outFile, img)
	if err != nil {
		fmt.Printf("エラー: 画像をエンコードできません: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("変換完了: %s に保存されました\n", outputFile)
}

func removeExtension(fileName string) string {
	ext := filepath.Ext(fileName)
	return strings.TrimSuffix(fileName, ext)
}
