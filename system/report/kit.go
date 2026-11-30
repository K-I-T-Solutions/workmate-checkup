// .kit-Export (system/report/kit.go)
//
// Schreibt den Report als K.I.T.-Container (.kit, Typ "checkup", Version 1):
//   manifest.json  format, version, type, id, created, author, files{pfad: sha256}
//   data.json      {"checkup": {...Metadaten}, "report": <Report als JSON>}
//   README.md      der lesbare Text-Report (FormatText)
// Prüfen mit: kitfile verify <datei.kit>

package report

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"
)

const (
	kitFormat  = "kit"
	kitVersion = 1
	kitType    = "checkup"
	kitMIME    = "application/vnd.kit-solutions+zip"
	agentName  = "workmate-checkup"
)

type kitManifest struct {
	Format  string            `json:"format"`
	Version int               `json:"version"`
	Type    string            `json:"type"`
	MIME    string            `json:"mime"`
	ID      string            `json:"id"`
	Created string            `json:"created"`
	Author  string            `json:"author"`
	Files   map[string]string `json:"files"`
}

type kitData struct {
	Checkup struct {
		ID       string `json:"id"`
		Erstellt string `json:"erstellt"`
		Agent    string `json:"agent"`
		Hostname string `json:"hostname"`
		Anlass   string `json:"anlass,omitempty"`
	} `json:"checkup"`
	Report Report `json:"report"`
}

func kitSum(b []byte) string {
	h := sha256.Sum256(b)
	return "sha256:" + hex.EncodeToString(h[:])
}

// SaveKit schreibt den Report als .kit-Datei. path darf ein Verzeichnis oder ein Dateiname sein.
// anlass ist optional (z. B. "vorher", "nachher", "ticket").
func (r Report) SaveKit(path, anlass string) (string, error) {
	ts := r.Timestamp.Format("2006-01-02_15-04-05")
	id := fmt.Sprintf("%s_%s", r.SystemInfo.Hostname, ts)
	if st, err := os.Stat(path); err == nil && st.IsDir() {
		path = filepath.Join(path, fmt.Sprintf("workmate-checkup_%s.kit", ts))
	}

	var d kitData
	d.Checkup.ID = id
	d.Checkup.Erstellt = r.Timestamp.Format(time.RFC3339)
	d.Checkup.Agent = agentName
	d.Checkup.Hostname = r.SystemInfo.Hostname
	d.Checkup.Anlass = anlass
	d.Report = r

	dataJSON, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return "", fmt.Errorf("data.json: %w", err)
	}
	files := map[string][]byte{
		"data.json": append(dataJSON, '\n'),
		"README.md": []byte(r.FormatText()),
	}

	m := kitManifest{
		Format: kitFormat, Version: kitVersion, Type: kitType, MIME: kitMIME,
		ID: id, Created: time.Now().Format(time.RFC3339), Author: "K.I.T. Solutions",
		Files: map[string]string{},
	}
	for name, b := range files {
		m.Files[name] = kitSum(b)
	}
	manJSON, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return "", fmt.Errorf("manifest.json: %w", err)
	}

	f, err := os.Create(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	zw := zip.NewWriter(f)
	write := func(name string, b []byte) error {
		w, err := zw.Create(name)
		if err != nil {
			return err
		}
		_, err = w.Write(b)
		return err
	}
	if err := write("manifest.json", append(manJSON, '\n')); err != nil {
		return "", err
	}
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		if err := write(n, files[n]); err != nil {
			return "", err
		}
	}
	if err := zw.Close(); err != nil {
		return "", err
	}
	return path, nil
}
