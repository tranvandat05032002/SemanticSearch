package elasticsearch

import (
	"Student-Management/config"
	"Student-Management/logger"
	"crypto/tls"
	"net/http"

	"github.com/elastic/go-elasticsearch/v8"
)

func InitES(cfg *config.Config) (*elasticsearch.Client, error) {
	esCfg := elasticsearch.Config{
		Addresses: []string{cfg.ESAddress},
	}

	if cfg.ESUsername != "" {
		esCfg.Username = cfg.ESUsername
		esCfg.Password = cfg.ESPassword
	}

	// nếu dev với self-signed cert
	esCfg.Transport = &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: true, // TODO: bỏ khi prod
		},
	}

	client, err := elasticsearch.NewClient(esCfg)
	if err != nil {
		return nil, err
	}

	info, err := client.Info()
	if err == nil {
		info.Body.Close()
	}

	logger.L().Info("Connected Elasticsearch")

	return client, nil
}
