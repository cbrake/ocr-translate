# Google OCR Translate

A Go program that uses Google Cloud Vision API to perform OCR on images or PDF files and then translates the extracted text using Google Translate API. The program supports both directories of images and multi-page PDF files as input.

## Features

- **OCR Processing**: Extract text from images using Google Cloud Vision API
- **PDF Support**: Convert multi-page PDFs to high-quality images (200 DPI) for OCR
- **Translation**: Translate extracted text using Google Translate API
- **Date Formatting**: Automatically formats dates (e.g., "January 6 (Tuesday)") with proper line breaks
- **HTML Entity Decoding**: Converts HTML entities like `&#39;` and `&quot;` to normal characters
- **Clean Output**: Pages are labeled as "Page 1", "Page 2", etc. for easy reading

## Prerequisites

1. **Google Cloud Project**: Create a Google Cloud project and enable the Vision API and Translate API
2. **Authentication**: Set up authentication using one of these methods:
   - Set the `GOOGLE_APPLICATION_CREDENTIALS` environment variable to point to your service account key file
   - Or pass the credentials file path as a command line argument

## Setup

1. **Install dependencies**:

   ```bash
   go mod tidy
   ```

2. **Set up Google Cloud authentication**:
   ```bash
   export GOOGLE_APPLICATION_CREDENTIALS="path/to/your/credentials.json"
   ```

## Usage

```bash
go run main.go <input_path> <target_language> [original_file] [translated_file] [credentials_file]
```

### Parameters

- `input_path`: Path to image directory OR PDF file
- `target_language`: Target language code (e.g., "en", "es", "fr", "de")
- `original_file` (optional): Output file for original text (default: "original_text.txt")
- `translated_file` (optional): Output file for translated text (default: "translated_text.txt")
- `credentials_file` (optional): Path to Google Cloud credentials JSON file

### Examples

```bash
# Process images in ./images directory, translate to English
go run main.go ./images en

# Process a PDF file, translate to Spanish
go run main.go document.pdf es

# Process images, translate to French, save to custom files
go run main.go ./photos fr original.txt translated.txt

# Use specific credentials file
go run main.go document.pdf en original.txt translated.txt ./credentials.json
```

## Supported Input Formats

### Images

- JPEG (.jpg, .jpeg)
- PNG (.png)
- GIF (.gif)
- BMP (.bmp)
- TIFF (.tiff, .tif)
- WebP (.webp)

### Documents

- PDF (.pdf) - Multi-page PDFs are converted to high-quality images for OCR

## Output Format

The program creates two separate text files:

### Original Text File

```
=== Page 1 ===
[Original extracted text from OCR]

---

=== Page 2 ===
[Original extracted text from OCR]

---
```

### Translated Text File

```
=== Page 1 ===
[Translated text with formatted dates]

January 6 (Tuesday): Meeting details...

January 7 (Wednesday): Another entry...

---

=== Page 2 ===
[Translated text continues...]

---
```

## Date Formatting

The program automatically formats dates in the translated text:

- Dates like "January 6 (Tuesday)" are kept on single lines
- Two line breaks are added before each date for better readability
- Supports various date formats including abbreviated months (Jan., Feb., etc.)
- Handles German month names (Januar, Februar, etc.)

## Language Codes

Common language codes for translation:

- `en` - English
- `es` - Spanish
- `fr` - French
- `de` - German
- `it` - Italian
- `pt` - Portuguese
- `ru` - Russian
- `ja` - Japanese
- `ko` - Korean
- `zh` - Chinese (Simplified)

For a complete list, see [Google Translate supported languages](https://cloud.google.com/translate/docs/languages).

## Error Handling

The program will:

- Skip files that are not images or PDFs
- Continue processing other files if OCR or translation fails for one page/image
- Log errors for individual files without stopping the entire process
- Only process files with detected text (skips images with no text)
- Clean up temporary files created during PDF processing

## Build

To build a standalone executable:

```bash
go build -o ocr-translate
./ocr-translate ./images en
./ocr-translate document.pdf es
```

## Testing

Run the unit tests:

```bash
go test -v
```

The tests cover the date formatting functionality to ensure proper text processing.

## Dependencies

- [Google Cloud Vision API](https://cloud.google.com/vision) - For OCR processing
- [Google Cloud Translate API](https://cloud.google.com/translate) - For text translation
- [go-fitz](https://github.com/gen2brain/go-fitz) - For PDF to image conversion
