package pixhost

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const (
	HostPixhostTo = "pixhost.to"
	HostPixhostCC = "pixhost.cc"
	HostImgbox    = "imgbox"
	HostImgBB     = "imgbb"
)

type imageUploader interface {
	name() string
	upload(context.Context, string) (string, string, string, error)
}

type uploadFunc struct {
	host string
	fn   func(context.Context, string) (string, string, string, error)
}

func (u uploadFunc) name() string {
	return u.host
}

func (u uploadFunc) upload(ctx context.Context, path string) (string, string, string, error) {
	return u.fn(ctx, path)
}

func normalizeHost(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "", "pixhost", HostPixhostTo:
		return HostPixhostTo
	case "pixhost_cc", HostPixhostCC:
		return HostPixhostCC
	case HostImgbox:
		return HostImgbox
	case HostImgBB:
		return HostImgBB
	default:
		return ""
	}
}

func newImageUploader(ctx context.Context, client *http.Client, options UploadOptions) (imageUploader, error) {
	host := normalizeHost(options.Host)
	switch host {
	case HostPixhostTo:
		return uploadFunc{host: host, fn: func(ctx context.Context, path string) (string, string, string, error) {
			return uploadSingleImage(ctx, client, endpoint(), path)
		}}, nil
	case HostPixhostCC:
		return uploadFunc{host: host, fn: func(ctx context.Context, path string) (string, string, string, error) {
			return uploadSingleImage(ctx, client, "https://api.pixhost.cc/images", path)
		}}, nil
	case HostImgbox:
		session, err := newImgboxSession(ctx, client)
		if err != nil {
			return nil, err
		}
		return uploadFunc{host: host, fn: session.upload}, nil
	case HostImgBB:
		apiKey := strings.TrimSpace(options.ImgBBAPIKey)
		if apiKey == "" {
			return nil, errors.New("imgbb API Key 不能为空")
		}
		return uploadFunc{host: host, fn: func(ctx context.Context, path string) (string, string, string, error) {
			return uploadImgBB(ctx, client, apiKey, path)
		}}, nil
	default:
		return nil, fmt.Errorf("不支持的图床 %q", options.Host)
	}
}

type imgBBResponse struct {
	Success bool `json:"success"`
	Data    struct {
		URL        string `json:"url"`
		URLViewer  string `json:"url_viewer"`
		DisplayURL string `json:"display_url"`
		Image      struct {
			URL string `json:"url"`
		} `json:"image"`
		Thumb struct {
			URL string `json:"url"`
		} `json:"thumb"`
		Medium struct {
			URL string `json:"url"`
		} `json:"medium"`
	} `json:"data"`
}

func uploadImgBB(ctx context.Context, client *http.Client, apiKey, imagePath string) (string, string, string, error) {
	content, err := os.ReadFile(imagePath)
	if err != nil {
		return "", "", "", err
	}
	form := url.Values{}
	form.Set("key", apiKey)
	form.Set("image", base64.StdEncoding.EncodeToString(content))
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.imgbb.com/1/upload", strings.NewReader(form.Encode()))
	if err != nil {
		return "", "", "", err
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	var payload imgBBResponse
	if err := doJSON(client, request, &payload); err != nil {
		return "", "", "", err
	}
	if !payload.Success {
		return "", "", "", errors.New("imgbb 返回上传失败")
	}
	directURL := firstNonEmpty(payload.Data.Image.URL, payload.Data.URL, payload.Data.DisplayURL)
	thumbnailURL := firstNonEmpty(payload.Data.Medium.URL, payload.Data.Thumb.URL, directURL)
	viewerURL := strings.TrimSpace(payload.Data.URLViewer)
	if directURL == "" || thumbnailURL == "" || viewerURL == "" {
		return "", "", "", errors.New("imgbb 响应缺少图片地址")
	}
	return directURL, thumbnailURL, viewerURL, nil
}

type imgboxSession struct {
	client        *http.Client
	csrfToken     string
	tokenID       string
	tokenSecret   string
	galleryID     string
	gallerySecret string
}

var imgboxCSRFPattern = regexp.MustCompile(`(?i)<meta[^>]+name=["']csrf-token["'][^>]+content=["']([^"']+)["']|<meta[^>]+content=["']([^"']+)["'][^>]+name=["']csrf-token["']`)

func newImgboxSession(ctx context.Context, client *http.Client) (*imgboxSession, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://imgbox.com/", nil)
	if err != nil {
		return nil, err
	}
	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	body, readErr := io.ReadAll(response.Body)
	response.Body.Close()
	if readErr != nil {
		return nil, readErr
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, fmt.Errorf("imgbox 首页返回 HTTP %d", response.StatusCode)
	}
	match := imgboxCSRFPattern.FindSubmatch(body)
	if len(match) < 3 {
		return nil, errors.New("imgbox 页面缺少 CSRF token")
	}
	csrfToken := firstNonEmpty(string(match[1]), string(match[2]))

	form := url.Values{
		"gallery":          {"true"},
		"gallery_title":    {""},
		"comments_enabled": {"0"},
	}
	request, err = http.NewRequestWithContext(ctx, http.MethodPost, "https://imgbox.com/ajax/token/generate", strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Header.Set("X-CSRF-Token", csrfToken)

	var token struct {
		TokenID       any `json:"token_id"`
		TokenSecret   any `json:"token_secret"`
		GalleryID     any `json:"gallery_id"`
		GallerySecret any `json:"gallery_secret"`
	}
	if err := doJSON(client, request, &token); err != nil {
		return nil, err
	}
	session := &imgboxSession{
		client:        client,
		csrfToken:     csrfToken,
		tokenID:       fmt.Sprint(token.TokenID),
		tokenSecret:   fmt.Sprint(token.TokenSecret),
		galleryID:     nullableToken(token.GalleryID),
		gallerySecret: nullableToken(token.GallerySecret),
	}
	if session.tokenID == "<nil>" || session.tokenID == "" || session.tokenSecret == "<nil>" || session.tokenSecret == "" {
		return nil, errors.New("imgbox token 响应无效")
	}
	return session, nil
}

func (s *imgboxSession) upload(ctx context.Context, imagePath string) (string, string, string, error) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	fields := map[string]string{
		"token_id":         s.tokenID,
		"token_secret":     s.tokenSecret,
		"gallery_id":       s.galleryID,
		"gallery_secret":   s.gallerySecret,
		"content_type":     "1",
		"thumbnail_size":   "350r",
		"comments_enabled": "0",
	}
	for name, value := range fields {
		if err := writer.WriteField(name, value); err != nil {
			return "", "", "", err
		}
	}
	file, err := os.Open(imagePath)
	if err != nil {
		return "", "", "", err
	}
	defer file.Close()
	part, err := writer.CreateFormFile("files[]", filepath.Base(imagePath))
	if err != nil {
		return "", "", "", err
	}
	if _, err := io.Copy(part, file); err != nil {
		return "", "", "", err
	}
	if err := writer.Close(); err != nil {
		return "", "", "", err
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://imgbox.com/upload/process", &body)
	if err != nil {
		return "", "", "", err
	}
	request.Header.Set("Content-Type", writer.FormDataContentType())
	request.Header.Set("X-CSRF-Token", s.csrfToken)

	var payload struct {
		Files []struct {
			OriginalURL  string `json:"original_url"`
			ThumbnailURL string `json:"thumbnail_url"`
			ViewerURL    string `json:"url"`
		} `json:"files"`
	}
	if err := doJSON(s.client, request, &payload); err != nil {
		return "", "", "", err
	}
	if len(payload.Files) == 0 || payload.Files[0].OriginalURL == "" || payload.Files[0].ThumbnailURL == "" || payload.Files[0].ViewerURL == "" {
		return "", "", "", errors.New("imgbox 响应缺少图片地址")
	}
	return payload.Files[0].OriginalURL, payload.Files[0].ThumbnailURL, payload.Files[0].ViewerURL, nil
}

func doJSON(client *http.Client, request *http.Request, target any) error {
	response, err := client.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return err
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return fmt.Errorf("HTTP %d: %s", response.StatusCode, strings.TrimSpace(string(body)))
	}
	if err := json.Unmarshal(body, target); err != nil {
		return err
	}
	return nil
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func nullableToken(value any) string {
	if value == nil {
		return "null"
	}
	result := fmt.Sprint(value)
	if result == "" || result == "<nil>" {
		return "null"
	}
	return result
}
