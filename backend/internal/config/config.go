package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
	"gopkg.in/yaml.v3"
)

type Config struct {
	Server  ServerConfig  `yaml:"server"`
	Jira    JiraConfig    `yaml:"jira"`
	CORS    CORSConfig    `yaml:"cors"`
	Queries QueriesConfig `yaml:"queries"`
	Logging LoggingConfig `yaml:"logging"`
}

type ServerConfig struct {
	Port        string `yaml:"port"`
	Host        string `yaml:"host"`
	Environment string `yaml:"environment"`
}

type JiraConfig struct {
	Host       string     `yaml:"host"`
	User       string     `yaml:"-"` // From env
	APIToken   string     `yaml:"-"` // From env
	ProjectKey string     `yaml:"project_key"`
	MaxResults int        `yaml:"max_results"`
	Timeout    int        `yaml:"timeout"`
	Users      []JiraUser `yaml:"users"`
	FieldNames FieldNames `yaml:"field_names"`
}

type JiraUser struct {
	Username string `yaml:"username"`
	Active   bool   `yaml:"active"`
}

type FieldNames struct {
	TargetStart string `yaml:"target_start"`
	TargetEnd   string `yaml:"target_end"`
}

type CORSConfig struct {
	AllowedOrigins []string `yaml:"allowed_origins"`
	AllowedMethods []string `yaml:"allowed_methods"`
	AllowedHeaders []string `yaml:"allowed_headers"`
}

type QueryConfig struct {
	JQL    string   `yaml:"jql"`
	Fields []string `yaml:"fields"`
}

type QueriesConfig struct {
	Features     QueryConfig `yaml:"features"`
	UserBacklog  QueryConfig `yaml:"user_backlog"`
	UserActivity QueryConfig `yaml:"user_activity"`
}

type LoggingConfig struct {
	Level  string `yaml:"level"`
	Format string `yaml:"format"`
	Output string `yaml:"output"`
}

func Load() (*Config, error) {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		fmt.Println("No .env file found, reading from environment")
	}

	// Find config file
	configPath := findConfigFile()

	// Load YAML configuration
	configFile, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file from %s: %w", configPath, err)
	}

	var config Config
	if err := yaml.Unmarshal(configFile, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	// Override with environment variables
	config.Jira.User = os.Getenv("JIRA_USER")
	config.Jira.APIToken = os.Getenv("JIRA_API_TOKEN")

	if host := os.Getenv("JIRA_HOST"); host != "" {
		config.Jira.Host = host
	}
	if projectKey := os.Getenv("JIRA_PROJECT_KEY"); projectKey != "" {
		config.Jira.ProjectKey = projectKey
	}
	if port := os.Getenv("SERVER_PORT"); port != "" {
		config.Server.Port = ":" + port
	}
	if env := os.Getenv("ENVIRONMENT"); env != "" {
		config.Server.Environment = env
	}

	return &config, nil
}

func findConfigFile() string {
	// Look for config file in multiple locations
	possiblePaths := []string{
		"config.yaml",
		"configs/config.yaml",
		"./configs/config.yaml",
		"../configs/config.yaml",
	}

	for _, path := range possiblePaths {
		if _, err := os.Stat(path); err == nil {
			absPath, _ := filepath.Abs(path)
			fmt.Printf("Using config file: %s\n", absPath)
			return path
		}
	}

	// Default to configs/config.yaml
	return "configs/config.yaml"
}

func (c *Config) GetUserByUsername(username string) (*JiraUser, error) {
	for _, user := range c.Jira.Users {
		if user.Username == username && user.Active {
			return &user, nil
		}
	}
	return nil, fmt.Errorf("user %s not found or inactive", username)
}

func (c *Config) GetAllActiveUsers() []JiraUser {
	var activeUsers []JiraUser
	for _, user := range c.Jira.Users {
		if user.Active {
			activeUsers = append(activeUsers, user)
		}
	}
	return activeUsers
}

func (c *Config) Validate() error {
	if c.Jira.Host == "" {
		return fmt.Errorf("jira host is required")
	}
	if c.Jira.User == "" {
		return fmt.Errorf("jira user is required")
	}
	if c.Jira.APIToken == "" {
		return fmt.Errorf("jira API token is required")
	}
	if c.Jira.ProjectKey == "" {
		return fmt.Errorf("jira project key is required")
	}
	if c.Server.Port == "" {
		return fmt.Errorf("server port is required")
	}
	if len(c.Jira.Users) == 0 {
		return fmt.Errorf("at least one user must be configured")
	}
	return nil
}
