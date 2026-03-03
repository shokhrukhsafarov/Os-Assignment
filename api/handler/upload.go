package handler

import (
	"context"
	"fmt"
	"mime/multipart"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type File struct {
	File *multipart.FileHeader `form:"image" binding:"required"`
}

type Path struct {
	ImageUrl string `json:"url"`
	// Filename string `json:"filename"`
	// Hash     string `json:"hash"`
}

func (h *Handler) UploadImage(c *gin.Context) {
	var (
		file          File
		bucket        = "images"
		minioAccess   = "minioadmin"
		minioSecret   = "minioadmin123"
		minioEndpoint = "minio:9000"
		minioProtocol = false
		baseURL       = "http://localhost:9000"
	)

	if err := c.ShouldBind(&file); err != nil {
		h.handlerResponse(c, "upload image", http.StatusBadRequest, err.Error())
		return
	}

	contentType := file.File.Header.Get("Content-Type")
	if !strings.HasPrefix(contentType, "image/") {
		h.handlerResponse(c, "upload image", http.StatusBadRequest, "only image files are allowed")
		return
	}

	fName := uuid.New().String()

	sanitizedFilename := strings.ReplaceAll(file.File.Filename, " ", "")
	sanitizedFilename = fmt.Sprintf("%s_%s", fName, sanitizedFilename)

	src, err := file.File.Open()
	if err != nil {
		h.handlerResponse(c, "failed to open file", http.StatusBadRequest, err.Error())
		return
	}
	defer src.Close()

	minioClient, err := minio.New(minioEndpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(minioAccess, minioSecret, ""),
		Secure: minioProtocol,
	})
	if err != nil {
		h.handlerResponse(c, "upload image", http.StatusInternalServerError, fmt.Sprintf("failed to initialize MinIO client: %v", err))
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	exists, err := minioClient.BucketExists(ctx, bucket)
	if err != nil {
		h.handlerResponse(c, "upload image", http.StatusInternalServerError, fmt.Sprintf("error checking bucket existence: %v", err))
		return
	}

	if !exists {
		err = minioClient.MakeBucket(ctx, bucket, minio.MakeBucketOptions{Region: "us-east-1"})
		if err != nil {
			h.handlerResponse(c, "upload image", http.StatusInternalServerError, fmt.Sprintf("failed to create bucket: %v", err))
			return
		}
	}

	_, err = minioClient.PutObject(context.Background(), bucket, sanitizedFilename, src, file.File.Size, minio.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		h.handlerResponse(c, "upload image", http.StatusInternalServerError, fmt.Sprintf("failed to upload image: %v", err))
		return
	}

	imageURL := fmt.Sprintf("%s/%s/%s", baseURL, bucket, sanitizedFilename)

	h.handlerResponse(c, "upload image", http.StatusCreated, Path{
		ImageUrl: imageURL,
	})
}
