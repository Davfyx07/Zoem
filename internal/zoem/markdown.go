package zoem

import (
	"bytes"
	"errors"

	"gopkg.in/yaml.v3"
)

// splitFrontMatter separa el bloque de propiedades (entre la primera línea
// "---" y la siguiente) del cuerpo libre. Solo el primer bloque cuenta.
func splitFrontMatter(data []byte) (front []byte, body string, err error) {
	data = bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
	if !bytes.HasPrefix(data, []byte("---\n")) {
		return nil, "", errors.New("falta el bloque de propiedades (---) al inicio")
	}
	rest := data[4:]
	if bytes.HasPrefix(rest, []byte("---\n")) || bytes.Equal(rest, []byte("---")) {
		return nil, string(bytes.TrimPrefix(bytes.TrimPrefix(rest, []byte("---")), []byte("\n"))), nil
	}
	i := bytes.Index(rest, []byte("\n---\n"))
	if i < 0 {
		if bytes.HasSuffix(rest, []byte("\n---")) {
			return rest[:len(rest)-3], "", nil
		}
		return nil, "", errors.New("falta el '---' que cierra las propiedades")
	}
	return rest[:i+1], string(rest[i+5:]), nil
}

// markdown serializa v como bloque de propiedades seguido de body.
func markdown(v any, body string) ([]byte, error) {
	front, err := yaml.Marshal(v)
	if err != nil {
		return nil, err
	}
	return append(append(append([]byte("---\n"), front...), "---\n"...), body...), nil
}
