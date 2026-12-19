package syncer

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func buildGitAuthURL(repoURL, token string) string {
	if token != "" && strings.HasPrefix(repoURL, "https://") {
		return "https://" + url.QueryEscape(token) + "@" + strings.TrimPrefix(repoURL, "https://")
	}
	return repoURL
}

func PushToGit(ctx context.Context, userID string, bundle SyncBundle, repoURL, token string) error {
	if strings.TrimSpace(repoURL) == "" {
		return fmt.Errorf("не указан GIT_URL в .env")
	}

	tmpDir, err := os.MkdirTemp("", "vaultnotes-git-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmpDir)

	authURL := buildGitAuthURL(repoURL, token)

	if err := exec.CommandContext(ctx, "git", "clone", "--depth", "1", authURL, tmpDir).Run(); err != nil {
		initCmd := exec.CommandContext(ctx, "git", "init")
		initCmd.Dir = tmpDir
		_ = initCmd.Run()
	}

	userSubDir := filepath.Join(tmpDir, userID)
	if err := os.MkdirAll(userSubDir, 0755); err != nil {
		return err
	}

	for filename, content := range bundle.Markdown {
		if err := os.WriteFile(filepath.Join(userSubDir, filename), []byte(content), 0644); err != nil {
			return err
		}
	}

	for relPath, imgBytes := range bundle.Assets {
		fullPath := filepath.Join(userSubDir, filepath.FromSlash(relPath))
		_ = os.MkdirAll(filepath.Dir(fullPath), 0755)
		if err := os.WriteFile(fullPath, imgBytes, 0644); err != nil {
			return err
		}
	}

	cmds := [][]string{
		{"git", "config", "user.email", "vaultnotes@local"},
		{"git", "config", "user.name", "VaultNotes"},
		{"git", "checkout", "-B", "main"},
		{"git", "add", "."},
	}
	for _, args := range cmds {
		c := exec.CommandContext(ctx, args[0], args[1:]...)
		c.Dir = tmpDir
		if out, err := c.CombinedOutput(); err != nil {
			return fmt.Errorf("%s: %s", strings.Join(args, " "), string(out))
		}
	}

	commitCmd := exec.CommandContext(ctx, "git", "commit", "-m", "Sync notes for "+userID)
	commitCmd.Dir = tmpDir
	_, _ = commitCmd.CombinedOutput()

	pushCmd := exec.CommandContext(ctx, "git", "push", "-u", authURL, "main")
	pushCmd.Dir = tmpDir
	if out, err := pushCmd.CombinedOutput(); err != nil {
		safeOut := strings.ReplaceAll(string(out), token, "***")
		return fmt.Errorf("git push: %s", safeOut)
	}
	return nil
}

func PullFromGit(ctx context.Context, userID, repoURL, token string) (map[string]string, error) {
	result := make(map[string]string)
	if strings.TrimSpace(repoURL) == "" {
		return result, nil
	}

	tmpDir, err := os.MkdirTemp("", "vaultnotes-pull-*")
	if err != nil {
		return result, err
	}
	defer os.RemoveAll(tmpDir)

	authURL := buildGitAuthURL(repoURL, token)
	if err := exec.CommandContext(ctx, "git", "clone", "--depth", "1", authURL, tmpDir).Run(); err != nil {
		return result, nil
	}

	userSubDir := filepath.Join(tmpDir, userID)
	entries, err := os.ReadDir(userSubDir)
	if err != nil {
		return result, nil
	}

	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".md") {
			data, err := os.ReadFile(filepath.Join(userSubDir, e.Name()))
			if err == nil {
				result[e.Name()] = strings.ReplaceAll(string(data), "\r\n", "\n")
			}
		}
	}

		if assetEntries, err := os.ReadDir(filepath.Join(userSubDir, "assets")); err == nil {
		for _, ae := range assetEntries {
			if !ae.IsDir() {
				info, _ := ae.Info()
				var sz int64
				if info != nil {
					sz = info.Size()
				}
				result["assets/"+ae.Name()] = fmt.Sprintf("[Изображение в GitHub: %s (%d байт)]", ae.Name(), sz)
			}
		}
	}

	return result, nil
}

func DeleteFromGit(ctx context.Context, userID, filename, repoURL, token string) error {
	tmpDir, err := os.MkdirTemp("", "vaultnotes-git-del-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmpDir)

	authURL := buildGitAuthURL(repoURL, token)
	if err := exec.CommandContext(ctx, "git", "clone", "--depth", "1", authURL, tmpDir).Run(); err != nil {
		return nil
	}

	_ = os.Remove(filepath.Join(tmpDir, userID, filename))
	for _, args := range [][]string{
		{"git", "config", "user.email", "vaultnotes@local"},
		{"git", "config", "user.name", "VaultNotes"},
		{"git", "add", "-A"},
	} {
		c := exec.CommandContext(ctx, args[0], args[1:]...)
		c.Dir = tmpDir
		_ = c.Run()
	}
	c := exec.CommandContext(ctx, "git", "commit", "-m", "Remove "+filename)
	c.Dir = tmpDir
	_ = c.Run()

	p := exec.CommandContext(ctx, "git", "push", authURL, "main")
	p.Dir = tmpDir
	_, err = p.CombinedOutput()
	return err
}
