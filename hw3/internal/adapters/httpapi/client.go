package httpapi

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"

	"github.com/1chous/kpo/hw3/internal/domain"
)

type Client struct {
	base string
	name string
	http *http.Client
}

func NewClient(base, name string, client *http.Client) (*Client, error) {
	u, err := url.Parse(base)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") || u.RawQuery != "" || u.Fragment != "" || u.User != nil {
		return nil, fmt.Errorf("некорректный URL сервиса %s", name)
	}
	return &Client{base: strings.TrimRight(base, "/"), name: name, http: client}, nil
}

func (c *Client) request(ctx context.Context, method, path, contentType string, data []byte) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	response, err := c.http.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			return nil, &RemoteError{Service: c.name, Status: 504, Message: "истекло время ожидания"}
		}
		return nil, &RemoteError{Service: c.name, Status: 503, Message: "сервис недоступен"}
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, 2*domain.MaxFileSize+1))
	if err != nil {
		return nil, &RemoteError{Service: c.name, Status: 502, Message: "ответ оборван"}
	}
	if len(body) > 2*domain.MaxFileSize {
		return nil, &RemoteError{Service: c.name, Status: 502, Message: "слишком большой ответ"}
	}
	if response.StatusCode >= 200 && response.StatusCode < 300 {
		return body, nil
	}
	var apiError APIError
	if json.Unmarshal(body, &apiError) != nil || apiError.Message == "" {
		apiError.Message = "некорректный ответ сервиса"
	}
	status := response.StatusCode
	if status != 400 && status != 404 && status != 413 && status != 503 && status != 504 {
		status = 502
	}
	return nil, &RemoteError{Service: c.name, Status: status, Message: apiError.Message}
}

func (c *Client) json(ctx context.Context, method, path string, input, output any) error {
	var data []byte
	var err error
	if input != nil {
		data, err = json.Marshal(input)
		if err != nil {
			return err
		}
	}
	body, err := c.request(ctx, method, path, "application/json", data)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(body, output); err != nil {
		return &RemoteError{Service: c.name, Status: 502, Message: "некорректный JSON"}
	}
	return nil
}

type StoreClient struct{ *Client }
type AnalysisClient struct{ *Client }

func (c StoreClient) Upload(ctx context.Context, student, assignment, filename string, data []byte) (domain.Submission, error) {
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	if err := w.WriteField("student_id", student); err != nil {
		return domain.Submission{}, err
	}
	if err := w.WriteField("assignment_id", assignment); err != nil {
		return domain.Submission{}, err
	}
	f, err := w.CreateFormFile("file", filename)
	if err != nil {
		return domain.Submission{}, err
	}
	if _, err := f.Write(data); err != nil {
		return domain.Submission{}, err
	}
	if err := w.Close(); err != nil {
		return domain.Submission{}, err
	}
	response, err := c.request(ctx, "POST", "/artifacts", w.FormDataContentType(), body.Bytes())
	if err != nil {
		return domain.Submission{}, err
	}
	var result domain.Submission
	if err := json.Unmarshal(response, &result); err != nil || domain.ValidateID(result.ID) != nil {
		return result, &RemoteError{Service: c.name, Status: 502, Message: "некорректные метаданные"}
	}
	return result, nil
}

func (c StoreClient) Get(ctx context.Context, id string) (domain.Submission, []byte, error) {
	var artifact domain.Artifact
	err := c.json(ctx, "GET", "/artifacts/"+url.PathEscape(id), nil, &artifact)
	return artifact.Submission, artifact.Content, err
}

func (c StoreClient) List(ctx context.Context, assignment string) ([]domain.Submission, error) {
	var result []domain.Submission
	err := c.json(ctx, "GET", "/assignments/"+url.PathEscape(assignment)+"/submissions", nil, &result)
	return result, err
}

func (c AnalysisClient) Analyze(ctx context.Context, id string) (domain.Report, error) {
	var result domain.Report
	err := c.json(ctx, "POST", "/reports", map[string]string{"artifact_id": id}, &result)
	return result, err
}

func (c AnalysisClient) Get(ctx context.Context, id string) (domain.Report, error) {
	var result domain.Report
	err := c.json(ctx, "GET", "/reports/"+url.PathEscape(id), nil, &result)
	return result, err
}

func (c AnalysisClient) List(ctx context.Context, assignment string) ([]domain.Report, error) {
	var result []domain.Report
	err := c.json(ctx, "GET", "/assignments/"+url.PathEscape(assignment)+"/reports", nil, &result)
	return result, err
}
