package mcndockerclient

import (
	"context"
	"fmt"
	"net/http"

	"github.com/docker/machine/libmachine/cert"
	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/network"
	"github.com/moby/moby/client"
	v1 "github.com/opencontainers/image-spec/specs-go/v1"
)

// DockerClient creates a docker client for a given host.
func DockerClient(dockerHost DockerHost) (*client.Client, error) {
	url, err := dockerHost.URL()
	if err != nil {
		return nil, err
	}

	tlsConfig, err := cert.ReadTLSConfig(url, dockerHost.AuthOptions())
	if err != nil {
		return nil, fmt.Errorf("Unable to read TLS config: %s", err)
	}

	httpClient := &http.Client{
		Transport:     &http.Transport{TLSClientConfig: tlsConfig},
		CheckRedirect: client.CheckRedirect,
	}

	return client.New(
		client.WithHTTPClient(httpClient),
		client.WithHost(url),
		client.WithAPIVersionNegotiation(),
	)
}

// CreateContainer creates a docker container.
func CreateContainer(dockerHost DockerHost, config *container.Config, hostConfig *container.HostConfig, name string) error {
	docker, err := DockerClient(dockerHost)
	if err != nil {
		return err
	}

	ctx := context.Background()

	pull, err := docker.ImagePull(ctx, config.Image, client.ImagePullOptions{})
	if err != nil {
		return fmt.Errorf("Unable to pull image: %w", err)
	}
	if err = pull.Wait(ctx); err != nil {
		return fmt.Errorf("Unable to pull image: %w", err)
	}

	containerCreateResp, err := docker.ContainerCreate(ctx, client.ContainerCreateOptions{
		Config:           config,
		HostConfig:       hostConfig,
		NetworkingConfig: &network.NetworkingConfig{},
		Platform:         &v1.Platform{},
		Name:             name,
	})
	if err != nil {
		return fmt.Errorf("Error while creating container: %s", err)
	}

	if _, err = docker.ContainerStart(ctx, containerCreateResp.ID, client.ContainerStartOptions{}); err != nil {
		return fmt.Errorf("Error while starting container: %s", err)
	}

	return nil
}
