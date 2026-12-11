package session

// SourcePath is where a file of a cited source is on the shelf: the file
// a set names under `from: <key>` and `file: <path>`, found by the one
// lookup the sets' terrain, moon and tables use. near is the folder of
// the set; its sources.yaml, or the nearest one above it, lists the key.
// file empty is the source's own file. Nothing is downloaded: a refusal
// names the missing shelf setting, the unknown key, or the absent file.
func SourcePath(key, file, near string) (string, error) {
	asset, err := pinnedAssetAt(key, file, near, "")
	if err != nil {
		return "", err
	}
	return asset.path, nil
}
