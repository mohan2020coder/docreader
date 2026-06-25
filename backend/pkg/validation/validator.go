package validation

import (
	"fmt"
	"mime/multipart"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

var validate *validator.Validate

var supportedFileTypes = map[string]bool{
	".pdf":  true,
	".docx": true,
	".txt":  true,
	".csv":  true,
	".xlsx": true,
	".xls":  true,
	".png":  true,
	".jpg":  true,
	".jpeg": true,
	".gif":  true,
	".tiff": true,
	".bmp":  true,
}

var mimeTypeMap = map[string]string{
	".pdf":  "application/pdf",
	".docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	".txt":  "text/plain",
	".csv":  "text/csv",
	".xlsx": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	".xls":  "application/vnd.ms-excel",
	".png":  "image/png",
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".gif":  "image/gif",
	".tiff": "image/tiff",
	".bmp":  "image/bmp",
}

func init() {
	validate = validator.New()

	_ = validate.RegisterValidation("uuid", func(fl validator.FieldLevel) bool {
		_, err := uuid.Parse(fl.Field().String())
		return err == nil
	})

	_ = validate.RegisterValidation("filetype", func(fl validator.FieldLevel) bool {
		ext := strings.ToLower(filepath.Ext(fl.Field().String()))
		return supportedFileTypes[ext]
	})

	_ = validate.RegisterValidation("slug", func(fl validator.FieldLevel) bool {
		re := regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
		return re.MatchString(fl.Field().String())
	})

	_ = validate.RegisterValidation("role", func(fl validator.FieldLevel) bool {
		role := fl.Field().String()
		switch role {
		case "admin", "member", "viewer":
			return true
		}
		return false
	})
}

func Validate(s interface{}) error {
	err := validate.Struct(s)
	if err != nil {
		validationErrors := make(map[string]string)
		for _, err := range err.(validator.ValidationErrors) {
			field := strings.ToLower(err.Field())
			validationErrors[field] = fmt.Sprintf(
				"Field '%s' failed validation on the '%s' tag",
				err.Field(), err.Tag(),
			)
		}
		return &ValidationError{
			Errors: validationErrors,
		}
	}
	return nil
}

type ValidationError struct {
	Errors map[string]string
}

func (e *ValidationError) Error() string {
	return "validation failed"
}

func ValidateFileHeader(header *multipart.FileHeader) error {
	if header == nil {
		return fmt.Errorf("no file provided")
	}

	if header.Size == 0 {
		return fmt.Errorf("file is empty")
	}

	ext := strings.ToLower(filepath.Ext(header.Filename))
	if !supportedFileTypes[ext] {
		return fmt.Errorf("unsupported file type: %s", ext)
	}

	return nil
}

func IsSupportedFileType(filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	return supportedFileTypes[ext]
}

func GetMimeType(filename string) string {
	ext := strings.ToLower(filepath.Ext(filename))
	if mime, ok := mimeTypeMap[ext]; ok {
		return mime
	}
	return "application/octet-stream"
}

func ValidatePagination(page, limit int) (int, int) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	return page, limit
}
