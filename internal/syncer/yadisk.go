package syncer

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

const yandexDiskAPI = "https://cloud-api.yandex.net/v1/disk/resources"

func UploadToYaDisk(ctx context.Context, userID string, bundle SyncBundle, token, baseFolder string) error {
	if strings.TrimSpace(token) == "" {
		return fmt.Errorf("не указан YADISK_TOKEN в .env")
	}
	if strings.TrimSpace(baseFolder) == "" {
		baseFolder = "VaultNotes"
	}

	client := &http.Client{}
	authHeader := "OAuth " + strings.TrimSpace(token)
	userFolder := baseFolder + "/" + userID

	dirs := []string{baseFolder, userFolder}
	if len(bundle.Assets) > 0 {
		dirs = append(dirs, userFolder+"/assets")
	}
	for _, folder := range dirs {
		mkReq, _ := http.NewRequestWithContext(ctx, "PUT", yandexDiskAPI+"?path="+url.QueryEscape(folder), nil)
		mkReq.Header.Set("Authorization", authHeader)
		if mkResp, err := client.Do(mkReq); err == nil {
			mkResp.Body.Close()
		}
	}

	uploadBytes := func(relPath string, data []byte) error {
		remotePath := userFolder + "/" + relPath
		getURL := yandexDiskAPI + "/upload?overwrite=true&path=" + url.QueryEscape(remotePath)

		req, _ := http.NewRequestWithContext(ctx, "GET", getURL, nil)
		req.Header.Set("Authorization", authHeader)
		resp, err := client.Do(req)
		if err != nil {
			return err
		}

		var uploadInfo struct {
			Href    string `json:"href"`
			Message string `json:"message"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&uploadInfo)
		resp.Body.Close()

		if resp.StatusCode >= 400 || uploadInfo.Href == "" {
			return fmt.Errorf("ошибка Яндекс Диска (%d): %s", resp.StatusCode, uploadInfo.Message)
		}

		putReq, _ := http.NewRequestWithContext(ctx, "PUT", uploadInfo.Href, bytes.NewReader(data))
		putResp, err := client.Do(putReq)
		if err != nil {
			return err
		}
		putResp.Body.Close()
		return nil
	}

	for filename, content := range bundle.Markdown {
		if err := uploadBytes(filename, []byte(content)); err != nil {
			return err
		}
	}

	for relAssetPath, imgBytes := range bundle.Assets {
		if err := uploadBytes(relAssetPath, imgBytes); err != nil {
			return err
		}
	}

	return nil
}

func PullFromYaDisk(ctx context.Context, userID, token, baseFolder string) (map[string]string, error) {
	result := make(map[string]string)
	if strings.TrimSpace(token) == "" {
		return result, nil
	}
	if strings.TrimSpace(baseFolder) == "" {
		baseFolder = "VaultNotes"
	}

	targetFolder := baseFolder + "/" + userID
	client := &http.Client{}
	authHeader := "OAuth " + strings.TrimSpace(token)

	req, _ := http.NewRequestWithContext(ctx, "GET", yandexDiskAPI+"?path="+url.QueryEscape(targetFolder)+"&limit=100", nil)
	req.Header.Set("Authorization", authHeader)
	resp, err := client.Do(req)
	if err != nil {
		return result, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return result, nil
	}

	var listResp struct {
		Embedded struct {
			Items []struct {
				Name string `json:"name"`
				Type string `json:"type"`
				File string `json:"file"`
			} `json:"items"`
		} `json:"_embedded"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&listResp); err != nil {
		return result, err
	}

	for _, item := range listResp.Embedded.Items {
		if item.Type != "file" || !strings.HasSuffix(item.Name, ".md") || item.File == "" {
			continue
		}
		fResp, err := client.Get(item.File)
		if err != nil {
			continue
		}
		data, _ := io.ReadAll(fResp.Body)
		fResp.Body.Close()
		result[item.Name] = strings.ReplaceAll(string(data), "\r\n", "\n")
	}

	assetsReq, _ := http.NewRequestWithContext(ctx, "GET", yandexDiskAPI+"?path="+url.QueryEscape(targetFolder+"/assets")+"&limit=100", nil)
	assetsReq.Header.Set("Authorization", authHeader)
	if aResp, err := client.Do(assetsReq); err == nil {
		var aList struct {
			Embedded struct {
				Items []struct {
					Name string `json:"name"`
					Type string `json:"type"`
					Size int64  `json:"size"`
				} `json:"items"`
			} `json:"_embedded"`
		}
		if json.NewDecoder(aResp.Body).Decode(&aList) == nil {
			for _, item := range aList.Embedded.Items {
				if item.Type == "file" {
					result["assets/"+item.Name] = fmt.Sprintf("[Изображение на Яндекс Диске: %s (%d байт)]", item.Name, item.Size)
				}
			}
		}
		aResp.Body.Close()
	}

	return result, nil
}

func DeleteFromYaDisk(ctx context.Context, userID, filename, token, baseFolder string) error {
	if baseFolder == "" {
		baseFolder = "VaultNotes"
	}
	remotePath := baseFolder + "/" + userID + "/" + filename
	req, _ := http.NewRequestWithContext(ctx, "DELETE", yandexDiskAPI+"?permanently=true&path="+url.QueryEscape(remotePath), nil)
	req.Header.Set("Authorization", "OAuth "+strings.TrimSpace(token))
	resp, err := (&http.Client{}).Do(req)
	if err == nil {
		resp.Body.Close()
	}
	return err
}
