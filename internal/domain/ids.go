package domain

import "swarm/internal/platform/id"

func NewRunID() string {
	return id.New("run")
}

func NewArtifactID() string {
	return id.New("artifact")
}
