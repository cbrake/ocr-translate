package main

import (
	"context"
	"fmt"
	"html"
	"image/png"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	vision "cloud.google.com/go/vision/v2/apiv1"
	"cloud.google.com/go/vision/v2/apiv1/visionpb"
	translate "cloud.google.com/go/translate"
	"github.com/gen2brain/go-fitz"
	"golang.org/x/text/language"
	"google.golang.org/api/option"
)

type Config struct {
	InputPath        string
	TargetLanguage   string
	OriginalFile     string
	TranslatedFile   string
	CredentialsFile  string
}

func main() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: go run main.go <input_path> <target_language> [original_file] [translated_file] [credentials_file]")
		fmt.Println("  input_path: Path to image directory OR PDF file")
		fmt.Println("  target_language: Target language code (e.g., 'en', 'es', 'fr')")
		fmt.Println("Examples:")
		fmt.Println("  go run main.go ./images es original.txt translated.txt credentials.json")
		fmt.Println("  go run main.go document.pdf en original.txt translated.txt")
		os.Exit(1)
	}

	config := Config{
		InputPath:      os.Args[1],
		TargetLanguage: os.Args[2],
		OriginalFile:   "original_text.txt",
		TranslatedFile: "translated_text.txt",
		CredentialsFile: "",
	}

	if len(os.Args) > 3 {
		config.OriginalFile = os.Args[3]
	}
	if len(os.Args) > 4 {
		config.TranslatedFile = os.Args[4]
	}
	if len(os.Args) > 5 {
		config.CredentialsFile = os.Args[5]
	}

	if err := processImages(config); err != nil {
		log.Fatalf("Error processing images: %v", err)
	}

	fmt.Printf("OCR and translation completed. Original text saved to %s, translated text saved to %s\n", config.OriginalFile, config.TranslatedFile)
}

func isPDFFile(path string) bool {
	return strings.ToLower(filepath.Ext(path)) == ".pdf"
}

func getDisplayName(imagePath string, pageIndex int) string {
	// Always display as "Page X" format
	return fmt.Sprintf("Page %d", pageIndex+1)
}

func convertPDFToImages(pdfPath string) ([]string, error) {
	// Create temporary directory for PDF pages
	tempDir, err := os.MkdirTemp("", "pdf_pages_*")
	if err != nil {
		return nil, fmt.Errorf("failed to create temp directory: %v", err)
	}

	// Open PDF document
	doc, err := fitz.New(pdfPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open PDF: %v", err)
	}
	defer doc.Close()

	pageCount := doc.NumPage()
	fmt.Printf("PDF has %d pages\n", pageCount)

	// Convert each page to PNG image
	var imageFiles []string
	for pageNum := 0; pageNum < pageCount; pageNum++ {
		// Render page as image with higher DPI for better OCR quality
		// Default DPI is 72, we'll use 200 for better OCR results
		img, err := doc.ImageDPI(pageNum, 200.0)
		if err != nil {
			log.Printf("Failed to render page %d: %v", pageNum+1, err)
			continue
		}

		// Save image to file
		outputFile := filepath.Join(tempDir, fmt.Sprintf("page_%03d.png", pageNum+1))
		
		// Create the output file
		file, err := os.Create(outputFile)
		if err != nil {
			log.Printf("Failed to create output file for page %d: %v", pageNum+1, err)
			continue
		}

		// Encode as PNG using standard library
		err = png.Encode(file, img)
		file.Close()
		
		if err != nil {
			log.Printf("Failed to save image for page %d: %v", pageNum+1, err)
			continue
		}

		imageFiles = append(imageFiles, outputFile)
		fmt.Printf("Converted page %d to %s\n", pageNum+1, outputFile)
	}

	if len(imageFiles) == 0 {
		return nil, fmt.Errorf("no images could be generated from PDF pages")
	}
	
	return imageFiles, nil
}

func processImages(config Config) error {
	ctx := context.Background()

	// Initialize Vision API client
	var visionClient *vision.ImageAnnotatorClient
	var err error
	
	if config.CredentialsFile != "" {
		visionClient, err = vision.NewImageAnnotatorClient(ctx, option.WithCredentialsFile(config.CredentialsFile))
	} else {
		visionClient, err = vision.NewImageAnnotatorClient(ctx)
	}
	if err != nil {
		return fmt.Errorf("failed to create vision client: %v", err)
	}
	defer visionClient.Close()

	// Initialize Translate API client
	var translateClient *translate.Client
	if config.CredentialsFile != "" {
		translateClient, err = translate.NewClient(ctx, option.WithCredentialsFile(config.CredentialsFile))
	} else {
		translateClient, err = translate.NewClient(ctx)
	}
	if err != nil {
		return fmt.Errorf("failed to create translate client: %v", err)
	}
	defer translateClient.Close()

	// Create output files
	originalFile, err := os.Create(config.OriginalFile)
	if err != nil {
		return fmt.Errorf("failed to create original file: %v", err)
	}
	defer originalFile.Close()

	translatedFile, err := os.Create(config.TranslatedFile)
	if err != nil {
		return fmt.Errorf("failed to create translated file: %v", err)
	}
	defer translatedFile.Close()

	// Determine if input is PDF or directory and get list of images to process
	var imagePaths []string
	var tempDir string
	
	if isPDFFile(config.InputPath) {
		fmt.Printf("Converting PDF to images: %s\n", config.InputPath)
		var err error
		imagePaths, err = convertPDFToImages(config.InputPath)
		if err != nil {
			return fmt.Errorf("failed to convert PDF: %v", err)
		}
		// Remember temp directory for cleanup
		if len(imagePaths) > 0 {
			tempDir = filepath.Dir(imagePaths[0])
		}
		defer func() {
			if tempDir != "" {
				os.RemoveAll(tempDir)
			}
		}()
	} else {
		// Process directory of images
		err := filepath.WalkDir(config.InputPath, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			ext := strings.ToLower(filepath.Ext(path))
			if isImageFile(ext) {
				imagePaths = append(imagePaths, path)
			}
			return nil
		})
		if err != nil {
			return fmt.Errorf("failed to scan directory: %v", err)
		}
	}

	// Process each image
	for i, path := range imagePaths {
		fmt.Printf("Processing: %s\n", path)

		// Perform OCR
		text, err := performOCR(ctx, visionClient, path)
		if err != nil {
			log.Printf("OCR failed for %s: %v", path, err)
			continue // Continue with other files
		}

		if strings.TrimSpace(text) == "" {
			log.Printf("No text detected in %s", path)
			continue
		}

		// Translate text
		translatedText, err := translateText(ctx, translateClient, text, config.TargetLanguage)
		if err != nil {
			log.Printf("Translation failed for %s: %v", path, err)
			continue // Continue with other files
		}

		// Get display name for the file header
		displayName := getDisplayName(path, i)

		// Write original text to original file
		_, err = fmt.Fprintf(originalFile, "=== %s ===\n", displayName)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(originalFile, "%s\n\n", text)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(originalFile, "---\n\n")
		if err != nil {
			return err
		}

		// Write translated text to translated file
		_, err = fmt.Fprintf(translatedFile, "=== %s ===\n", displayName)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(translatedFile, "%s\n\n", translatedText)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(translatedFile, "---\n\n")
		if err != nil {
			return err
		}
	}

	return nil
}

func isImageFile(ext string) bool {
	imageExts := []string{".jpg", ".jpeg", ".png", ".gif", ".bmp", ".tiff", ".tif", ".webp"}
	for _, imgExt := range imageExts {
		if ext == imgExt {
			return true
		}
	}
	return false
}

func performOCR(ctx context.Context, client *vision.ImageAnnotatorClient, imagePath string) (string, error) {
	// Read image file
	data, err := os.ReadFile(imagePath)
	if err != nil {
		return "", fmt.Errorf("failed to read image: %v", err)
	}

	// Create image object
	image := &visionpb.Image{
		Content: data,
	}

	// Perform text detection
	req := &visionpb.BatchAnnotateImagesRequest{
		Requests: []*visionpb.AnnotateImageRequest{
			{
				Image: image,
				Features: []*visionpb.Feature{
					{
						Type:       visionpb.Feature_TEXT_DETECTION,
						MaxResults: 1,
					},
				},
			},
		},
	}
	resp, err := client.BatchAnnotateImages(ctx, req)
	if err != nil {
		return "", fmt.Errorf("text detection failed: %v", err)
	}

	if len(resp.Responses) == 0 || len(resp.Responses[0].TextAnnotations) == 0 {
		return "", nil
	}

	return resp.Responses[0].TextAnnotations[0].Description, nil
}

func translateText(ctx context.Context, client *translate.Client, text, targetLang string) (string, error) {
	// Detect source language
	detections, err := client.DetectLanguage(ctx, []string{text})
	if err != nil {
		return "", fmt.Errorf("language detection failed: %v", err)
	}

	var sourceLang language.Tag
	if len(detections) > 0 && len(detections[0]) > 0 {
		sourceLang = detections[0][0].Language
	}

	// Parse target language
	targetLangTag, err := language.Parse(targetLang)
	if err != nil {
		return "", fmt.Errorf("invalid target language: %v", err)
	}

	// Skip translation if already in target language
	if sourceLang == targetLangTag {
		return text, nil
	}

	// Translate text
	var options *translate.Options
	if sourceLang != language.Und {
		options = &translate.Options{
			Source: sourceLang,
		}
	}
	translations, err := client.Translate(ctx, []string{text}, targetLangTag, options)
	if err != nil {
		return "", fmt.Errorf("translation failed: %v", err)
	}

	if len(translations) == 0 {
		return "", fmt.Errorf("no translation returned")
	}

	return formatTextWithDateBreaks(html.UnescapeString(translations[0].Text)), nil
}

func formatTextWithDateBreaks(text string) string {
	// Single comprehensive regex to match all date patterns
	// Order matters - more specific patterns first to avoid partial matches
	datePattern := regexp.MustCompile(`(` +
		// Full month names with day in parentheses (most specific)
		`(?:January|February|March|April|May|June|July|August|September|October|November|December)\s+\d{1,2}(?:st|nd|rd|th)?\s*\([A-Z][a-z]+\)|` +
		// Abbreviated month names with day in parentheses  
		`(?:Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec)\.?\s+\d{1,2}(?:st|nd|rd|th)?\s*\([A-Z][a-z]+\)|` +
		// Generic month names with day in parentheses (fallback)
		`[A-Z][a-z]{2,8}\s+\d{1,2}(?:st|nd|rd|th)?\s*\([A-Z][a-z]+\)|` +
		// Number followed by day in parentheses
		`\d{1,2}\.?\s*\([A-Z][a-z]+\)|` +
		// Month names without parentheses
		`(?:January|February|March|April|May|June|July|August|September|October|November|December|Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec)\.?\s+\d{1,2}(?:st|nd|rd|th)?|` +
		// Number followed by day of week without parentheses
		`\d{1,2}\.?\s+(?:Monday|Tuesday|Wednesday|Thursday|Friday|Saturday|Sunday|Mon|Tue|Wed|Thu|Fri|Sat|Sun)|` +
		// German month names
		`(?:Januar|Februar|März|April|Mai|Juni|Juli|August|September|Oktober|November|Dezember)\.?\s+\d{1,2}` +
		`)`)

	result := datePattern.ReplaceAllStringFunc(text, func(match string) string {
		return "\n\n" + match
	})

	// Clean up multiple consecutive newlines and trim leading newlines
	result = regexp.MustCompile(`\n{3,}`).ReplaceAllString(result, "\n\n")
	result = strings.TrimLeft(result, "\n")
	
	return result
}