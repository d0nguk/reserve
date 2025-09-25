package file

import (
	"fmt"
	"net/http"
	"path/filepath"
	"reserve_backend/common/utils"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type FileController interface {
	UploadImage() gin.HandlerFunc
	DownloadImage() gin.HandlerFunc
}

type FileControllerImpl struct {
}

var fileControllerInstance FileController = nil

func FileControllerInstance() FileController {
	if fileControllerInstance == nil {
		fileControllerInstance = &FileControllerImpl{}
	}

	return fileControllerInstance
}

func (con *FileControllerImpl) isAllowedFileType(filename string) bool {
	allowedExt := map[string]bool{
		".jpg":  true,
		".jpeg": true,
		".png":  true,
	}
	ext := strings.ToLower(filepath.Ext(filename))
	return allowedExt[ext]
}

func (con *FileControllerImpl) UploadImage() gin.HandlerFunc {
	return func(c *gin.Context) {
		file, err := c.FormFile("image")
		if err != nil {
			utils.FailureResponse(c, http.StatusBadRequest, "failed to parse image", nil)
			return
		}

		var imageURL string
		if file != nil {
			// 파일 확장자 검사
			if !con.isAllowedFileType(file.Filename) {
				utils.FailureResponse(c, http.StatusBadRequest, "Invalid file type. Only jpg, jpeg, png allowed", nil)
				return
			}

			// 파일명 생성 (타임스탬프 추가)
			ext := filepath.Ext(file.Filename)
			newFileName := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
			filePath := filepath.Join("/app/uploads", newFileName)

			// 파일 저장
			if err := c.SaveUploadedFile(file, filePath); err != nil {
				utils.FailureResponse(c, http.StatusInternalServerError, "Error saving file", nil)
				return
			}

			// imageURL = fmt.Sprintf("/download/%s", newFileName)
			imageURL = newFileName
		}

		utils.SuccessResponse(c, http.StatusOK, "success", imageURL)
	}
}

func (con *FileControllerImpl) getContentType(extension string) string {
	switch extension {
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	default:
		return "application/octet-stream"
	}
}

func (con *FileControllerImpl) DownloadImage() gin.HandlerFunc {
	return func(c *gin.Context) {
		filename := c.Param("filename")

		// 파일 경로 생성
		filePath := filepath.Join("/app/uploads", filename)

		// Content-Type 설정
		extension := filepath.Ext(filename)
		contentType := con.getContentType(extension)

		// 파일 제공
		c.Header("Content-Description", "File Transfer")
		c.Header("Content-Transfer-Encoding", "binary")
		c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
		c.Header("Content-Type", contentType)
		c.File(filePath)
	}
}
