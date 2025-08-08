package linker

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/lspaccatrosi16/dotty/internal/model"
)

func Link(profs []*model.Profile, preview bool, configPath string) error {
	for _, p := range profs {
		for k, v := range p.Configs {
			kPath, err := resolveCfgRelPath(k, configPath)
			if err != nil {
				return err
			}

			vPath, err := resolveHomePath(v)
			if err != nil {
				return err
			}

			_, err = os.Stat(kPath)
			if err != nil {
				return err
			}

			if err = dirExistsOrMake(preview, filepath.Dir(vPath)); err != nil {
				return err
			}

			if err = deleteTargetIfExists(preview, vPath); err != nil {
				return err
			}

			if err = link(preview, kPath, vPath); err != nil {
				return err
			}
		}
	}

	return nil
}

func deleteTargetIfExists(preview bool, path string) error {
	if _, err := os.Stat(path); err == nil {
		log.Println("DELETE " + path)
		if preview {
			return nil
		} else {
			return os.RemoveAll(path)
		}
	} else if os.IsNotExist(err) {
		return nil
	} else {
		return err
	}
}

func dirExistsOrMake(preview bool, path string) error {
	_, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return mkDirAll(preview, path)
		}
	}

	return nil
}

func link(preview bool, path, newpath string) error {
	log.Printf("SYMLINK %s => %s\n", path, newpath)
	if preview {
		return nil
	} else {
		return os.Symlink(path, newpath)
	}
}

func mkDirAll(preview bool, path string) error {
	log.Println("NEW DIRECTORY " + path)
	if preview {
		return nil
	} else {
		return os.MkdirAll(path, 0o655)
	}
}

func resolveCfgRelPath(path, configPath string) (string, error) {
	rPath, err := filepath.Rel(filepath.Dir(configPath), path)
	if err != nil {
		return "", err
	}

	aPath, err := filepath.Abs(rPath)
	if err != nil {
		return "", err
	}

	return resolveHomePath(aPath)
}

func resolveHomePath(path string) (string, error) {
	if strings.Contains(path, "~") {
		ev := os.Environ()
		if idx := slices.IndexFunc(ev, func(s string) bool {
			return strings.HasPrefix(s, "HOME")
		}); idx == -1 {
			return "", fmt.Errorf("could not get HOME environment variable")
		} else {
			home := strings.Split(ev[idx], "=")[1]
			return strings.ReplaceAll(path, "~", home), nil
		}
	}

	return path, nil
}
