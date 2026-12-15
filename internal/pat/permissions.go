package pat

import (
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"runtime"
)

const temporaryFileAttempts = 100

func replaceRootFile0600(root *os.Root, name string, raw []byte, check func() error) error {
	temporary, temporaryName, err := createPrivateTemporaryFile(root)
	if err != nil {
		return err
	}
	defer func() {
		_ = root.Remove(temporaryName)
	}()

	if runtime.GOOS != "windows" {
		if err := temporary.Chmod(0o600); err != nil {
			_ = temporary.Close()
			return err
		}
	}
	if _, err := temporary.Write(raw); err != nil {
		_ = temporary.Close()
		return err
	}
	if err := temporary.Sync(); err != nil {
		_ = temporary.Close()
		return err
	}
	if err := temporary.Close(); err != nil {
		return err
	}
	if check != nil {
		if err := check(); err != nil {
			return err
		}
	}
	return root.Rename(temporaryName, name)
}

func createPrivateTemporaryFile(root *os.Root) (*os.File, string, error) {
	for range temporaryFileAttempts {
		var random [16]byte
		if _, err := rand.Read(random[:]); err != nil {
			return nil, "", fmt.Errorf("generate temporary file name: %w", err)
		}
		name := fmt.Sprintf(".codex-pat-%x.tmp", random)
		file, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if errors.Is(err, os.ErrExist) {
			continue
		}
		return file, name, err
	}
	return nil, "", fmt.Errorf("create private temporary file: %w", os.ErrExist)
}
