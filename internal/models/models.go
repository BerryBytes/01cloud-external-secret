package models

import "time"

type ExternalSecretRequest struct {
	EnvironmentId     uint              `json:"environment_id"`
	Secrets           map[string]string `json:"secrets"`
	SecretName        string            `json:"secret_name"`
	Keys              string            `json:"keys"`
	Namespace         string            `json:"namespace"`
	Enabled           bool              `json:"enabled"`
	KubeconfigPath    string            `json:"kubeconfig_path"`
	Provider          string            `json:"provider"`
	AwsCredential     AwsCredential     `json:"aws_credential"`
	GcpCredential     GcpCredential     `json:"gcp_credential"`
	VaultCredential   VaultCredential   `json:"vault_credential"`
	EnvironmentType   int               `json:"environment_type"`
	AdditionalSetting AdditionalSetting `json:"additional_setting"`
	PluginUrl         string            `json:"plugin_url"`
	Annotations       map[string]string `json:"annotations"`
	Labels            map[string]string `json:"labels"`
}

type AdditionalSetting struct {
	RefreshInterval string `json:"refresh_interval"`
	CreationPolicy  string `json:"creation_policy"`
	DeletionPolicy  string `json:"deletion_policy"`
}

type AwsCredential struct {
	AccessKey string `json:"access_key"`
	SecretKey string `json:"secret_key"`
	Region    string `json:"region"`
}

type GcpCredential struct {
	ProjectId      string `json:"project_id"`
	ServiceAccount string `json:"service_account"`
}

type VaultCredential struct {
	Server  string `json:"server"`
	Path    string `json:"path"`
	Version string `json:"version"`
	Token   string `json:"token"`
}

type ExternalSecretResponse struct {
	EnvironmentId uint   `json:"environment_id"`
	SecretName    string `json:"secret_name"`
	Namespace     string `json:"namespace"`
	StatusMessage string `json:"message"`
	Reason        string `json:"reason"`
	Success       bool   `json:"success"`
	ErrorCode     int    `json:"error_code"`
}

type ErrorMessage struct {
	EnvironmentId int       `json:"environment_id"`
	Code          int       `json:"code"`
	Message       string    `json:"message"`
	Source        string    `json:"source"`
	Time          time.Time `json:"time"`
}
