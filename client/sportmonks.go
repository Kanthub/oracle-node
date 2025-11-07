package client

import (
	"fmt"
	"github.com/roothash-pay/oracle-node/store"
	"time"

	"github.com/pkg/errors"

	gresty "github.com/go-resty/resty/v2"
)

var errSportMonksHTTPError = errors.New("SportMonks HTTP Error")

// API 响应结构
type FixtureResponse struct {
	Data store.FixtureDetail `json:"data"`
}

type FixturesResponse struct {
	Data []store.FixtureDetail `json:"data"`
}

// SportMonksClient 客户端
type SportMonksClient struct {
	client   *gresty.Client
	apiToken string
}

func NewSportMonksClient(baseUrl, apiToken string) (*SportMonksClient, error) {
	client := gresty.New()
	client.SetBaseURL(baseUrl)
	client.SetTimeout(30 * time.Second)
	client.OnAfterResponse(func(c *gresty.Client, r *gresty.Response) error {
		statusCode := r.StatusCode()
		if statusCode >= 400 {
			method := r.Request.Method
			url := r.Request.URL
			return fmt.Errorf("%d cannot %s %s: %w", statusCode, method, url, errSportMonksHTTPError)
		}
		return nil
	})
	return &SportMonksClient{
		client:   client,
		apiToken: apiToken,
	}, nil
}

// GetFixturesByDate 获取指定日期的所有比赛
func (c *SportMonksClient) GetFixturesByDate(date string) ([]store.FixtureDetail, error) {
	var response FixturesResponse

	resp, err := c.client.R().
		SetResult(&response).
		SetPathParam("date", date).
		SetQueryParam("api_token", c.apiToken).
		Get("/football/fixtures/date/{date}")

	if err != nil {
		return nil, fmt.Errorf("cannot get fixtures by date: %w", err)
	}

	if resp.StatusCode() != 200 {
		return nil, errors.New("get fixtures by date failed")
	}

	return response.Data, nil
}

// GetFixtureByID 根据ID获取比赛详情 (包含 stage 和 scores)
func (c *SportMonksClient) GetFixtureByID(fixtureID int64) (*store.FixtureDetail, error) {
	var response FixtureResponse

	resp, err := c.client.R().
		SetResult(&response).
		SetPathParam("id", fmt.Sprintf("%d", fixtureID)).
		SetQueryParam("api_token", c.apiToken).
		SetQueryParam("include", "scores;stage").
		Get("/football/fixtures/{id}")

	if err != nil {
		return nil, fmt.Errorf("cannot get fixture by id: %w", err)
	}

	if resp.StatusCode() != 200 {
		return nil, errors.New("get fixture by id failed")
	}

	return &response.Data, nil
}

func (c *SportMonksClient) CheckFixtureIsFinished(fixtureID int64) (bool, error) {
	var response FixtureResponse

	resp, err := c.client.R().
		SetResult(&response).
		SetPathParam("id", fmt.Sprintf("%d", fixtureID)).
		SetQueryParam("api_token", c.apiToken).
		SetQueryParam("include", "stage").
		Get("/football/fixtures/{id}")

	if err != nil {
		return false, fmt.Errorf("cannot get fixture by id: %w", err)
	}

	if resp.StatusCode() != 200 {
		return false, errors.New("get fixture by id failed")
	}

	if response.Data.Stage != nil {
		return response.Data.Stage.Finished, nil
	}

	return false, nil
}
