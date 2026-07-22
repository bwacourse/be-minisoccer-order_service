package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"order-service/clients/config"
	"order-service/common/util"
	configApp "order-service/config"
	"order-service/constants"
	"order-service/domain/dto"
	"time"

	"github.com/google/uuid"
)

type FieldClient struct {
	client config.IClientConfig
}

type IFieldClient interface {
	GetFieldByUUID(context.Context, uuid.UUID) (*FieldData, error)
	UpdateStatus(*dto.UpdateFieldScheduleStatusRequest) error
}

func NewFieldClient(client config.IClientConfig) IFieldClient {
	return &FieldClient{
		client: client,
	}
}

func (f *FieldClient) GetFieldByUUID(ctx context.Context, uuid uuid.UUID) (*FieldData, error) {
	// Implementation for getting user by token
	unixTime := time.Now().Unix()
	generateAPIKey := fmt.Sprintf("%s:%s:%d",
		configApp.Config.AppName,
		f.client.SignatureKey(),
		unixTime)

	apiKey := util.GenerateSHA256(generateAPIKey)
	token := ctx.Value(constants.Token).(string)

	bearerToken := fmt.Sprintf("Bearer %s", token)

	var response FieldResponse

	request := f.client.Client().Clone().
		Set(constants.Authorization, bearerToken).
		Set(constants.XAPIKey, apiKey).
		Set(constants.XServiceName, configApp.Config.AppName).
		Set(constants.XRequestAt, fmt.Sprintf("%d", unixTime)).
		Get(fmt.Sprintf("%s/api/v1/field/%s", f.client.BaseURL(), uuid))

	resp, _, errs := request.EndStruct(&response)

	if len(errs) > 0 {
		return nil, errs[0]
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("user response: %s", response.Message)
	}

	return &response.Data, nil
}

func (f *FieldClient) UpdateStatus(request *dto.UpdateFieldScheduleStatusRequest) error {
	unixTime := time.Now().Unix()
	generateAPIKey := fmt.Sprintf("%s:%s:%d",
		configApp.Config.AppName,
		f.client.SignatureKey(),
		unixTime)

	apiKey := util.GenerateSHA256(generateAPIKey)

	body, err := json.Marshal(request)

	if err != nil {
		return err
	}

	resp, bodyResp, errs := f.client.Client().Clone().
		Post(fmt.Sprintf("%s/api/v1/field/schedule/status", f.client.BaseURL())).
		Set(constants.XAPIKey, apiKey).
		Set(constants.XServiceName, configApp.Config.AppName).
		Set(constants.XRequestAt, fmt.Sprintf("%d", unixTime)).
		Send(string(body)).
		End()

	if len(errs) > 0 {
		return nil, errs[0]
	}

	var response FieldResponse
	err = json.Unmarshal([]byte(bodyResp), &response)

	if resp.StatusCode != http.StatusCreated {

		if err != nil {
			return err
		}

		return fmt.Errorf("payment response: %s", response.Message)
	}

	if err != nil {
		return err
	}

	return nil
}
