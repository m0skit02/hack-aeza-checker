package service

import (
	models "aeza-checker/pkg/model"
	"aeza-checker/pkg/repository"
	"context"
	"fmt"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/network"
	"github.com/docker/docker/client"
	"github.com/google/uuid"
	"os"
	"time"
)

type AgentService struct {
	repo repository.Agent
}

func NewAgentService(repo repository.Agent) *AgentService {
	return &AgentService{repo: repo}
}

func (s *AgentService) Create(agent *models.Agent) (*models.Agent, error) {
	// 1) Сохраняем агента в БД
	_, err := s.repo.Create(agent)
	if err != nil {
		return nil, err
	}

	if err := startAgentContainer(*agent); err != nil {
		return nil, fmt.Errorf("failed to start agent container: %w", err)
	}

	return agent, nil
}

func (s *AgentService) GetByID(id uuid.UUID) (models.Agent, error) {
	return s.repo.GetByID(id)
}

func (s *AgentService) GetByToken(token string) (models.Agent, error) {
	return s.repo.GetByToken(token)
}

func (s *AgentService) List(status *string) ([]models.Agent, error) {
	return s.repo.List(status)
}

func (s *AgentService) Update(agent *models.Agent) error {
	return s.repo.Update(agent)
}

func (s *AgentService) Delete(id uuid.UUID) error {
	return s.repo.Delete(id)
}

func (s *AgentService) UpdateHeartbeat(id uuid.UUID) error {
	return s.repo.UpdateHeartbeat(id, time.Now())
}

func (s *AgentService) SetStatus(id uuid.UUID, status string) error {
	return s.repo.SetStatus(id, status)
}

func startAgentContainer(agent models.Agent) error {
	ctx := context.Background()
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return fmt.Errorf("docker client error: %w", err)
	}

	// Проверяем сеть
	networkName := "hackaton-aeza-checker_custom_net"
	networks, err := cli.NetworkList(ctx, network.ListOptions{})
	if err != nil {
		return fmt.Errorf("list networks error: %w", err)
	}

	var networkExists bool
	for _, n := range networks {
		if n.Name == networkName {
			networkExists = true
			break
		}
	}

	if !networkExists {
		return fmt.Errorf("network %s not found", networkName)
	}

	agentID := agent.ID.String()
	imageName := os.Getenv("AGENT_DOCKER_IMAGE_TAG")
	if imageName == "" {
		imageName = "agent-base:latest"
	}

	env := []string{
		"AGENT_ID=" + agentID,
		"AGENT_TOKEN=" + agent.Token,
		"API_URL=http://app:8080",
		"REDIS_HOST=redis",
		"REDIS_PORT=6379",
		"AGENT_NAME=" + agent.Name,
	}

	// Создаем контейнер без сети
	resp, err := cli.ContainerCreate(
		ctx,
		&container.Config{
			Image: imageName,
			Env:   env,
		},
		&container.HostConfig{},
		nil,
		nil,
		"agent-"+agentID[:8],
	)
	if err != nil {
		return fmt.Errorf("container create error: %w", err)
	}

	// Подключаем контейнер к сети Compose
	err = cli.NetworkConnect(ctx, networkName, resp.ID, &network.EndpointSettings{})
	if err != nil {
		return fmt.Errorf("network connect error: %w", err)
	}

	// Запускаем контейнер
	if err := cli.ContainerStart(ctx, resp.ID, container.StartOptions{}); err != nil {
		return fmt.Errorf("container start error: %w", err)
	}

	return nil
}
