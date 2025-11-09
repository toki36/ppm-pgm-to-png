package main

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"

	_ "github.com/jbuchbinder/gopnm" // PPM/PGM形式の画像をサポートするためにインポート
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go <input.ppm> ")
		os.Exit(1)
	} else if len(os.Args) > 31 {
		fmt.Println("Too many arguments")
		os.Exit(1)
	}

	inputFiles := os.Args[1:]

	err := os.Mkdir("converted_images", 0755)
	if err != nil && !os.IsExist(err) {
		fmt.Printf("エラー: ディレクトリを作成できません: %v\n", err)
		os.Exit(1)
	}

	successCount := 0
	failCount := 0

	for i, inputFile := range inputFiles {
		fmt.Printf("処理中: %s (%d/%d)\n", inputFile, i+1, len(inputFiles))
		err := convertImage(inputFile)
		if err != nil {
			fmt.Printf("エラー: 画像の変換に失敗しました: %v\n", err)
			failCount++
		} else {
			successCount++
		}
	}

	fmt.Printf("変換完了: %d/%d\n", successCount, len(inputFiles))
}

func removeExtension(fileName string) string {
	ext := filepath.Ext(fileName)
	return strings.TrimSuffix(fileName, ext)
}

func convertImage(inputFile string) error {
	file, err := os.Open(inputFile)
	if err != nil {
		return fmt.Errorf("エラー: 入力ファイルを開けません: %v", err)
	}

	defer file.Close()

	img, format, err := image.Decode(file)
	if err != nil {
		return fmt.Errorf("エラー: 画像をデコードできません: %v", err)
	}

	fmt.Printf("入力画像フォーマット: %s\n", format)

	baseName := filepath.Base(inputFile)
	outputFile := filepath.Join("converted_images", removeExtension(baseName)+".png")

	outFile, err := os.Create(outputFile)
	if err != nil {
		return fmt.Errorf("エラー: 出力ファイルを作成できません: %v", err)
	}

	defer outFile.Close()

	err = png.Encode(outFile, img)
	if err != nil {
		return fmt.Errorf("エラー: 画像をエンコードできません: %v", err)
	}
	return nil
}
