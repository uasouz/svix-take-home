package worker

import (
	"context"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"
	"log"
	"svix_scheduler/scheduler"
)

func (w *Worker) executeHashTask(_ context.Context, task scheduler.Task) error {

	salt := make([]byte, 16)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		log.Fatal(err)
	}

	iterations := 600000
	keyLen := 32

	derivedKey, err := pbkdf2.Key(sha256.New, task.Secret, salt, iterations, keyLen)
	if err != nil {
		return err
	}

	base64Encoded := base64.StdEncoding.EncodeToString(derivedKey)
	fmt.Println(base64Encoded)

	return nil

}
