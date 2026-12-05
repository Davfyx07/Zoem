package zoem

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const maxAttempts = 1000

// NewRequirement crea el esqueleto del siguiente REQ-<prefix>-NNN en estado
// Borrador, versión 0.1, y devuelve su ruta relativa.
func NewRequirement(root, prefix, title string, now time.Time) (string, error) {
	long := ""
	for name, p := range TypePrefix {
		if p == prefix {
			long = name
		}
	}
	if long == "" {
		return "", fmt.Errorf("prefijo desconocido: %s", prefix)
	}
	n, err := maxNumber(root, ReqDir, regexp.MustCompile(`^REQ-`+prefix+`-(\d{3,})\.md$`))
	if err != nil {
		return "", err
	}
	return createNext(root, func(i int) (string, any) {
		id := fmt.Sprintf("REQ-%s-%03d", prefix, n+1+i)
		return ReqDir + "/" + id + ".md", Requirement{
			ID: id, Type: long, Title: title, Version: "0.1",
			Date: now.Format("2006-01-02"), Status: "Borrador",
		}
	})
}

// NewTestCase crea el esqueleto del siguiente TC del requisito reqID
// (TC-FUN-001-A, -B, …) y devuelve su ruta relativa.
func NewTestCase(root, reqID, title string) (string, error) {
	if err := mustExist(root, ReqDir, reqID); err != nil {
		return "", err
	}
	base := "TC-" + strings.TrimPrefix(reqID, "REQ-")
	entries, err := readDirNames(root, TestDir)
	if err != nil {
		return "", err
	}
	count := 0
	for _, name := range entries {
		if strings.HasPrefix(name, base+"-") {
			count++
		}
	}
	return createNext(root, func(i int) (string, any) {
		id := base + "-" + suffix(count+i)
		return TestDir + "/" + id + ".md", TestCase{ID: id, Requirement: reqID, Title: title}
	})
}

// NewDefect crea el siguiente BUG-NNN asociado al caso tcID, en estado
// Abierto, y devuelve su ruta relativa.
func NewDefect(root, tcID, summary string) (string, error) {
	if err := mustExist(root, TestDir, tcID); err != nil {
		return "", err
	}
	n, err := maxNumber(root, DefectDir, regexp.MustCompile(`^BUG-(\d{3,})\.md$`))
	if err != nil {
		return "", err
	}
	return createNext(root, func(i int) (string, any) {
		id := fmt.Sprintf("BUG-%03d", n+1+i)
		return DefectDir + "/" + id + ".md", Defect{ID: id, Case: tcID, Summary: summary, Status: "Abierto"}
	})
}

// NewStory crea el esqueleto de la siguiente HU-NNN en estado Borrador.
func NewStory(root, title string) (string, error) {
	n, err := maxNumber(root, StoryDir, regexp.MustCompile(`^HU-(\d{3,})\.md$`))
	if err != nil {
		return "", err
	}
	return createNext(root, func(i int) (string, any) {
		id := fmt.Sprintf("HU-%03d", n+1+i)
		return StoryDir + "/" + id + ".md", Story{ID: id, Title: title, Status: "Borrador"}
	})
}

// suffix convierte 0,1,…,25,26,… en A,B,…,Z,AA,… (como las columnas de una hoja).
func suffix(n int) string {
	s := ""
	for n++; n > 0; n /= 26 {
		n--
		s = string(rune('A'+n%26)) + s
	}
	return s
}

// createNext prueba candidate(0), candidate(1)… creando el archivo con
// O_EXCL, de modo que dos procesos concurrentes nunca reciban el mismo ID.
func createNext(root string, candidate func(i int) (rel string, v any)) (string, error) {
	for i := 0; i < maxAttempts; i++ {
		rel, v := candidate(i)
		path := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return "", err
		}
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		data, err := markdown(v, "\n## Notas\n")
		if err == nil {
			_, err = f.Write(data)
		}
		if cerr := f.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			os.Remove(path)
			return "", err
		}
		return rel, nil
	}
	return "", fmt.Errorf("no se encontró un ID libre tras %d intentos", maxAttempts)
}

// maxNumber devuelve el mayor número capturado por re entre los archivos de dir (0 si no hay).
func maxNumber(root, dir string, re *regexp.Regexp) (int, error) {
	names, err := readDirNames(root, dir)
	max := 0
	for _, name := range names {
		if m := re.FindStringSubmatch(name); m != nil {
			if n, _ := strconv.Atoi(m[1]); n > max {
				max = n
			}
		}
	}
	return max, err
}

func readDirNames(root, dir string) ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(root, dir))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names, err
}

func mustExist(root, dir, id string) error {
	if _, err := os.Stat(filepath.Join(root, dir, id+".md")); errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("no existe: %s", id)
	} else if err != nil {
		return err
	}
	return nil
}
