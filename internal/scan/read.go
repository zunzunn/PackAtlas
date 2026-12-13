package scan

import (
	"fmt"
	"io"
	"os"
)

const maxManifestBytes = 8 << 20

// readManifest caps a single file before parsing. Manifests should be small;
// a bounded read also handles files that grow while a scan is in progress.
func readManifest(path string) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxManifestBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxManifestBytes {
		return nil, fmt.Errorf("manifest exceeds %d MiB limit: %s", maxManifestBytes>>20, path)
	}
	return data, nil
}
