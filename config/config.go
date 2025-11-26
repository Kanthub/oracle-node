package config

import (
	"os"
	"time"

	"gopkg.in/yaml.v2"
)

type Config struct {
	Node                   NodeConfig       `yaml:"node"`
	Manager                ManagerConfig    `yaml:"manager"`
	RhsChainRpc            string           `yaml:"rhs_chain_rpc"`
	RhsChainID             uint64           `yaml:"rhs_chain_id"`
	RhsChainStartingHeight uint64           `yaml:"rhs_chain_starting_height"`
	BlockStep              uint64           `yaml:"block_step"`
	OracleManagerAddress   string           `yaml:"oracle_manager_address"`
	BlsRegistryAddress     string           `yaml:"bls_registry_address"`
	CPUSDTPodAddress       string           `yaml:"cpusdt_pod_address"`
	VrfManagerAddress      string           `yaml:"vrf_manager_address"`
	VrfPodAddress          string           `yaml:"vrf_pod_address"`
	EventManagerAddress    string           `yaml:"event_manager_address"`
	EventPodAddress        string           `yaml:"event_pod_address"`
	KYCManagerAddress      string           `yaml:"kyc_manager_address"`
	KYCPodAddress          string           `yaml:"kyc_pod_address"`
	WorkMode               string           `yaml:"work_mode"`
	SportMonks             SportMonksConfig `yaml:"sportmonks"`
}

type NodeConfig struct {
	LevelDbFolder    string         `yaml:"level_db_folder"`
	ExchangeConfig   ExchangeConfig `yaml:"exchange_config"`
	KeyPath          string         `yaml:"key_path"`
	WsAddr           string         `yaml:"ws_addr"`
	SignTimeout      time.Duration  `yaml:"sign_timeout"`
	WaitScanInterval time.Duration  `yaml:"wait_scan_interval"`
}

type ManagerConfig struct {
	LevelDbFolder   string        `yaml:"level_db_folder"`
	NodeMembers     string        `yaml:"node_members"`
	SubmitPriceTime time.Duration `yaml:"submit_price_time"`
	SignTimeout     time.Duration `yaml:"sign_timeout"`
	WsAddr          string        `yaml:"ws_addr"`
}

type ExchangeConfig struct {
	BaseHttpUrl string `yaml:"base_http_url"`
	BaseWsUrl   string `yaml:"base_ws_url"`
}

type SportMonksConfig struct {
	ApiToken string `yaml:"api_token"`
	BaseUrl  string `yaml:"base_url"`
}

func NewConfig(path string) (*Config, error) {
	var config = new(Config)
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	err = yaml.Unmarshal(data, config)
	if err != nil {
		return nil, err
	}
	return config, nil
}
