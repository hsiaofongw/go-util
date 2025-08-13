package docker

import (
	"context"
	"errors"
	"fmt"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/filters"
	"github.com/docker/docker/client"
)

func NewDefaultDockerClient() (*client.Client, error) {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return nil, err
	}
	return cli, nil
}

func GetIDOfContainer(ctx context.Context, cli *client.Client, containerName string) (string, error) {
	if containerName == "" {
		return "", errors.New("no container name provided")
	}

	lstFlt := filters.NewArgs(
		filters.Arg("name", "^/"+containerName+"$"),
	)

	lstOpt := container.ListOptions{
		Limit:   1,
		Filters: lstFlt,
	}

	containers, err := cli.ContainerList(ctx, lstOpt)
	if err != nil {
		return "", err
	}

	if len(containers) == 0 {
		return "", fmt.Errorf("no such container: %s", containerName)
	}

	return containers[0].ID, nil
}

func GetPidOfContainer(ctx context.Context, cli *client.Client, containerName string) (int, error) {
	targetId, err := GetIDOfContainer(ctx, cli, containerName)
	if err != nil {
		return -1, err
	}

	cDetails, err := cli.ContainerInspect(ctx, targetId)
	if err != nil {
		return -1, err
	}

	if cDetails.State == nil {
		return -1, fmt.Errorf("can get container state of %s", containerName)
	}

	return cDetails.State.Pid, nil
}
