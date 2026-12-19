package syncer

import (
	"auth-service/internal/domain"
	"database/sql"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
)

type WordToken struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type DiffRow struct {
	Type string `json:"type"`
	OldNum int `json:"old_num,omitempty"`
	NewNum int `json:"new_num,omitempty"`
	OldText string `json:"old_text,omitempty"`
	NewText string `json:"new_text,omitempty"`
	OldWords []WordToken `json:"old_words,omitempty"`
	NewWords []WordToken `json:"new_words,omitempty"`
}

type FileDiff struct {
	Filename string `json:"filename"`
	Title string `json:"title"`
	Status string `json:"status"`
	LocalMD string `json:"local_md,omitempty"`
	RemoteMD string `json:"remote_md,omitempty"`
	Rows []DiffRow `json:"rows"`
}

type SyncBundle struct {
	Markdown map[string]string
	Assets map[string][]byte
}

var attachmentRegex = regexp.MustCompile(`\(attachment:([^)]+)\)`)

func SanitizeFilename(title string) string {
	bad := []string{"/", "\\", ":", "*", "?", "\"", "<", ">", "|"}
	name := strings.TrimSpace(title)
	for _, ch := range bad {
		name = strings.ReplaceAll(name, ch, "_")
	}
	if name == "" {
		name = "untitled"
	}
	return name + ".md"
}

func PrepareExportBundle(db *sql.DB, notes []*domain.Note) SyncBundle {
	bundle := SyncBundle{
		Markdown: make(map[string]string, len(notes)),
		Assets:   make(map[string][]byte),
	}

	for _, n := range notes {
		rawText := fmt.Sprintf("# %s\n\n%s", n.Title, n.Content)
		rawText = strings.ReplaceAll(rawText, "\r\n", "\n")

		processedText := attachmentRegex.ReplaceAllStringFunc(rawText, func(match string) string {
			sub := attachmentRegex.FindStringSubmatch(match)
			if len(sub) != 2 || db == nil {
				return match
			}
			imgID := sub[1]

			var contentType string
			var data []byte
			if err := db.QueryRow(`SELECT content_type, data FROM images WHERE id = $1`, imgID).Scan(&contentType, &data); err != nil {
				return match
			}

			ext := ".png"
			if strings.Contains(contentType, "jpeg") || strings.Contains(contentType, "jpg") {
				ext = ".jpg"
			} else if strings.Contains(contentType, "webp") {
				ext = ".webp"
			}

			assetRelPath := "assets/" + imgID + ext
			bundle.Assets[assetRelPath] = data
			return "(./" + assetRelPath + ")"
		})

		bundle.Markdown[SanitizeFilename(n.Title)] = processedText
	}

	return bundle
}

func CompareBundle(bundle SyncBundle, remoteFiles map[string]string) []FileDiff {
	var diffs []FileDiff

	for name, locText := range bundle.Markdown {
		title := strings.TrimSuffix(name, ".md")
		remText, exists := remoteFiles[name]
		if !exists {
			diffs = append(diffs, FileDiff{
				Filename: name,
				Title: title,
				Status: "new",
				LocalMD: locText,
				Rows: buildRows("", locText),
			})
			continue
		}

		status := "modified"
		if strings.TrimSpace(locText) == strings.TrimSpace(remText) {
			status = "same"
		}
		diffs = append(diffs, FileDiff{
			Filename: name,
			Title: title,
			Status: status,
			LocalMD: locText,
			RemoteMD: remText,
			Rows: buildRows(remText, locText),
		})
	}

	for relAsset, imgBytes := range bundle.Assets {
		remInfo, exists := remoteFiles[relAsset]
		localInfo := fmt.Sprintf("[Изображение из БД: %s (%d байт)]", filepath.Base(relAsset), len(imgBytes))
		if !exists {
			diffs = append(diffs, FileDiff{
				Filename: relAsset,
				Title: relAsset,
				Status: "new",
				LocalMD: localInfo,
				Rows: buildRows("", localInfo),
			})
		} else {
			diffs = append(diffs, FileDiff{
				Filename: relAsset,
				Title: relAsset,
				Status: "same",
				LocalMD: localInfo,
				RemoteMD: remInfo,
				Rows: buildRows(remInfo, localInfo),
			})
		}
	}

	for name, remText := range remoteFiles {
		_, inMD := bundle.Markdown[name]
		_, inAssets := bundle.Assets[name]
		if !inMD && !inAssets {
			diffs = append(diffs, FileDiff{
				Filename: name,
				Title: strings.TrimSuffix(name, ".md"),
				Status: "remote_only",
				RemoteMD: remText,
				Rows: buildRows(remText, ""),
			})
		}
	}

	if diffs == nil {
		return []FileDiff{}
	}
	return diffs
}

func buildRows(oldText, newText string) []DiffRow {
	var oldLines, newLines []string
	if oldText != "" {
		oldLines = strings.Split(strings.TrimRight(oldText, "\n"), "\n")
	}
	if newText != "" {
		newLines = strings.Split(strings.TrimRight(newText, "\n"), "\n")
	}

	m, n := len(oldLines), len(newLines)
	dp := make([][]int, m+1)
	for i := range dp {
		dp[i] = make([]int, n+1)
	}
	for i := m - 1; i >= 0; i-- {
		for j := n - 1; j >= 0; j-- {
			if oldLines[i] == newLines[j] {
				dp[i][j] = dp[i+1][j+1] + 1
			} else if dp[i+1][j] >= dp[i][j+1] {
				dp[i][j] = dp[i+1][j]
			} else {
				dp[i][j] = dp[i][j+1]
			}
		}
	}

	var rows []DiffRow
	i, j := 0, 0
	for i < m && j < n {
		if oldLines[i] == newLines[j] {
			rows = append(rows, DiffRow{Type: "same", OldNum: i + 1, NewNum: j + 1, OldText: oldLines[i], NewText: newLines[j]})
			i++
			j++
		} else if dp[i+1][j] == dp[i][j+1] {
			ow, nw := diffWords(oldLines[i], newLines[j])
			rows = append(rows, DiffRow{Type: "mod", OldNum: i + 1, NewNum: j + 1, OldWords: ow, NewWords: nw})
			i++
			j++
		} else if dp[i+1][j] > dp[i][j+1] {
			rows = append(rows, DiffRow{Type: "del", OldNum: i + 1, OldText: oldLines[i]})
			i++
		} else {
			rows = append(rows, DiffRow{Type: "add", NewNum: j + 1, NewText: newLines[j]})
			j++
		}
	}
	for i < m {
		rows = append(rows, DiffRow{Type: "del", OldNum: i + 1, OldText: oldLines[i]})
		i++
	}
	for j < n {
		rows = append(rows, DiffRow{Type: "add", NewNum: j + 1, NewText: newLines[j]})
		j++
	}
	return rows
}

func diffWords(oldStr, newStr string) ([]WordToken, []WordToken) {
	oldT := strings.Fields(oldStr)
	newT := strings.Fields(newStr)
	m, n := len(oldT), len(newT)

	dp := make([][]int, m+1)
	for i := range dp {
		dp[i] = make([]int, n+1)
	}
	for i := m - 1; i >= 0; i-- {
		for j := n - 1; j >= 0; j-- {
			if oldT[i] == newT[j] {
				dp[i][j] = dp[i+1][j+1] + 1
			} else if dp[i+1][j] >= dp[i][j+1] {
				dp[i][j] = dp[i+1][j]
			} else {
				dp[i][j] = dp[i][j+1]
			}
		}
	}

	var left, right []WordToken
	i, j := 0, 0
	for i < m && j < n {
		if oldT[i] == newT[j] {
			left = append(left, WordToken{Type: "same", Text: oldT[i]})
			right = append(right, WordToken{Type: "same", Text: newT[j]})
			i++
			j++
		} else if dp[i+1][j] >= dp[i][j+1] {
			left = append(left, WordToken{Type: "del", Text: oldT[i]})
			i++
		} else {
			right = append(right, WordToken{Type: "add", Text: newT[j]})
			j++
		}
	}
	for i < m {
		left = append(left, WordToken{Type: "del", Text: oldT[i]})
		i++
	}
	for j < n {
		right = append(right, WordToken{Type: "add", Text: newT[j]})
		j++
	}
	return left, right
}
