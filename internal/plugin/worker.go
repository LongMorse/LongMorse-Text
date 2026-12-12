package plugin

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
)

//go:embed worker/worker.js
var workerSource []byte

var workerSHA256 = computeWorkerSHA256()

func computeWorkerSHA256() string {
	sum := sha256.Sum256(workerSource)
	return hex.EncodeToString(sum[:])
}
