package domain

import (
	"bytes"
	"errors"
	"strings"
)

type Artifact struct {
	id               string
	originalFilename string
	content          []byte
}

func NewArtifact(id, originalFilename string, content []byte) (*Artifact, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("укажите ID артефакта")
	}
	if strings.TrimSpace(originalFilename) == "" {
		return nil, errors.New("укажите исходное имя файла")
	}
	return &Artifact{
		id:               id,
		originalFilename: originalFilename,
		content:          append([]byte{}, content...),
	}, nil
}

func (a Artifact) ID() string {
	return a.id
}

func (a Artifact) OriginalFilename() string {
	return a.originalFilename
}

func (a Artifact) SizeBytes() int64 {
	return int64(len(a.content))
}

func (a Artifact) Content() []byte {
	return bytes.Clone(a.content)
}
