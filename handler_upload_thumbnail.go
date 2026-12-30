package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/bootdotdev/learn-file-storage-s3-golang-starter/internal/auth"
	"github.com/google/uuid"
)

func (cfg *apiConfig) handlerUploadThumbnail(w http.ResponseWriter, r *http.Request) {
	videoIDString := r.PathValue("videoID")
	videoID, err := uuid.Parse(videoIDString)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid ID", err)
		return
	}

	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Couldn't find JWT", err)
		return
	}

	userID, err := auth.ValidateJWT(token, cfg.jwtSecret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Couldn't validate JWT", err)
		return
	}

	fmt.Println("uploading thumbnail for video", videoID, "by user", userID)

	const maxMemory = 10 << 20
	r.ParseMultipartForm(maxMemory)

	file, fileHeader, err := r.FormFile("thumbnail")
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "unable to parse form file", err)
		return
	}

	defer file.Close()

	mediaType := fileHeader.Header.Get("Content-Type")
	if mediaType == "" {
		respondWithError(w, http.StatusBadRequest, "missing Content-Type for thumbnail", err)
		return
	}

	// get the file extension without the "image/" text and create new file on filesystem
	fileExtension := strings.TrimPrefix(mediaType, "image/")
	fileName := fmt.Sprintf("%s.%s", videoIDString, fileExtension)
	newFile, err := os.Create(filepath.Join(cfg.assetsRoot, fileName))
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "error creating new file for thumbnail", err)
		return
	}

	// read the file's data to prepare for copying
	fileData, err := io.ReadAll(file)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "unable to read file data", err)
		return
	}

	fileContent := bytes.NewReader(fileData)

	_, err = io.Copy(newFile, fileContent)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "error copying thumbnail to destination", err)
		return
	}

	// get the video data so we can update its thumbnail URL data
	video, err := cfg.db.GetVideo(videoID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "unable to retrieve video data", err)
		return
	}

	if video.UserID != userID {
		respondWithError(w, http.StatusUnauthorized, "unauthorized user", err)
		return
	}

	// the thumbnail URL is now a filepath; update video metadata to reflect change
	newURL := fmt.Sprintf("http://localhost:%s/assets/%s.%s", cfg.port, videoIDString, fileExtension)
	video.ThumbnailURL = &newURL

	err = cfg.db.UpdateVideo(video)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "could not update video", err)
		return
	}

	updatedVideoData, err := cfg.db.GetVideo(videoID) // get the video with updated metadata from db
	if err != nil {
		respondWithError(w, http.StatusNotFound, "unable to retrieve video data", err)
		return
	}

	respondWithJSON(w, http.StatusOK, updatedVideoData)
}
