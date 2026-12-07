package helper

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/berrybytes/01cloud-external-secret/internal/models"
	"github.com/sirupsen/logrus"
)

func GetExternalSecretRequest(data interface{}) *models.ExternalSecretRequest {
	externalRequest := models.ExternalSecretRequest{}
	dataByte := data.([]byte)
	err := json.Unmarshal(dataByte, &externalRequest)
	if err != nil {
		logrus.Error("external request unmarshalling error :: ", err)
		return nil
	}
	return &externalRequest
}

var schemaKeys []string

func recursive(data interface{}, prefix string) {
	_data, ok := data.(map[string]interface{})
	if !ok {
		return
	}
	if __data, ok := _data["type"]; ok {
		if __data == "object" {
			if _prop, ok := _data["properties"]; ok {
				for ind, val := range _prop.(map[string]interface{}) {
					if prefix == "" {
						recursive(val, ind)
					} else {
						recursive(val, prefix+"."+ind)
					}
				}
			}
		} else {
			schemaKeys = append(schemaKeys, prefix)
		}
	}
}

func TemplateEnvironmentValidation(secretKeys []string, plugin_url string) error {
	file, _ := os.ReadFile(plugin_url + "/values.schema.json")
	res := make(map[string]interface{})
	err := json.Unmarshal([]byte(file), &res)
	if err != nil {
		return err
	}
	recursive(res, "")
	var reqKeys = []string{}
	for _, key := range schemaKeys {
		if !slices.Contains(secretKeys, key) {
			if key == "rwxEnable" {
				continue
			}
			reqKeys = append(reqKeys, key)
		}
	}
	if len(reqKeys) != 0 {
		return fmt.Errorf("external secret doesn't contain keys %s", strings.Join(reqKeys, ", "))
	}
	return nil
}

func ServiceTypeCheck(envType int, secretKeys []string, plugin_url string) error {
	if envType == 0 {
		schemaKeys = []string{}
		err := TemplateEnvironmentValidation(secretKeys, plugin_url)
		if err != nil {
			return err
		}
	}
	return nil
}
