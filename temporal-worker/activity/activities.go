package activity

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"temporal-worker/model"
)

// FetchUser — Activity: เรียก user-service GET /user/{citizen_id}
func FetchUser(ctx context.Context, citizenID string) (*model.UserInfo, error) {
	resp, err := http.Get(fmt.Sprintf("http://127.0.0.1:8000/user/%s", citizenID))
	if err != nil {
		return nil, fmt.Errorf("failed to call user-service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("user-service error: %s", string(body))
	}

	var user model.UserInfo
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return nil, err
	}

	return &user, nil
}

// FetchPolicies — Activity: เรียก policy-service GET /policies/{citizen_id}
func FetchPolicies(ctx context.Context, citizenID string) (*model.PoliciesInfo, error) {
	resp, err := http.Get(fmt.Sprintf("http://127.0.0.1:8001/policies/%s", citizenID))
	if err != nil {
		return nil, fmt.Errorf("failed to call policy-service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("policy-service error: %s", string(body))
	}

	var policies model.PoliciesInfo
	if err := json.NewDecoder(resp.Body).Decode(&policies); err != nil {
		return nil, err
	}

	return &policies, nil
}
