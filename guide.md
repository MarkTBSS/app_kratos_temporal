# Kratos + Temporal: User & Policy Services

## ภาพรวม

```
Client → GET /user/{citizen_id}/policy
              ↓
        [user-service :8000] → Start Temporal Workflow
              ↓
        [Temporal Worker]
          Activity 1: เรียก user-service → ได้ user info
          Activity 2: เรียก policy-service → ได้ policy list
              ↓
        Workflow return: { user + policies รวมกัน }
              ↓
        [user-service] → return JSON ให้ Client
```

## โครงสร้าง folder

```
app_kratos_temporal/
├── user-service/              ← Kratos service (port 8000)
│   ├── api/user/v1/
│   ├── cmd/server/
│   ├── configs/
│   └── internal/
│       ├── biz/
│       ├── conf/
│       ├── data/
│       ├── server/
│       └── service/
├── policy-service/            ← Kratos service (port 8001)
│   ├── api/policy/v1/
│   ├── cmd/server/
│   ├── configs/
│   └── internal/
│       ├── biz/
│       ├── conf/
│       ├── data/
│       ├── server/
│       └── service/
└── temporal-worker/           ← Temporal workflow + activities + worker
    ├── workflow/
    │   └── get_user_policy.go
    ├── activity/
    │   └── activities.go
    ├── model/
    │   └── model.go
    ├── worker/
    │   └── main.go
    ├── start/
    │   └── main.go
    └── go.mod
```

---

## Part A: User Service (port 8000)

### A1. สร้างโปรเจกต์

```bash
mkdir user-service
cd user-service
go mod init user-service
```

### A2. สร้าง proto

```bash
kratos proto add api/user/v1/user.proto
```

แก้เนื้อหา:

```protobuf
syntax = "proto3";

package api.user.v1;

import "google/api/annotations.proto";

option go_package = "user-service/api/user/v1;v1";

service User {
  rpc GetUser (GetUserRequest) returns (GetUserReply) {
    option (google.api.http) = {
      get: "/user/{citizen_id}"
    };
  }
}

message GetUserRequest {
  string citizen_id = 1;
}

message GetUserReply {
  string citizen_id = 1;
  string name = 2;
  string email = 3;
}
```

### A3. Generate

```bash
kratos proto client api/user/v1/user.proto
```

### A4. สร้าง configs/config.yaml

```yaml
server:
  http:
    addr: ":8000"
```

### A5. สร้าง internal/conf/conf.go

```go
package conf

type Config struct {
	Server ServerConfig
}

type ServerConfig struct {
	HTTP HTTPConfig
}

type HTTPConfig struct {
	Addr string
}
```

### A6. สร้าง internal/biz/model.go

```go
package biz

// User — entity เก็บข้อมูล user
type User struct {
	CitizenID string
	Name      string
	Email     string
}
```

### A7. สร้าง internal/biz/user.go

```go
package biz

import "fmt"

type UserRepo interface {
	FindByCitizenID(citizenID string) (*User, error)
}

type UserUsecase struct {
	repo UserRepo
}

func NewUserUsecase(repo UserRepo) *UserUsecase {
	return &UserUsecase{repo: repo}
}

func (uc *UserUsecase) GetUser(citizenID string) (*User, error) {
	user, err := uc.repo.FindByCitizenID(citizenID)
	if err != nil {
		return nil, fmt.Errorf("user %s not found", citizenID)
	}
	return user, nil
}
```

### A8. สร้าง internal/data/user.go

```go
package data

import (
	"fmt"
	"user-service/internal/biz"
)

type userRepo struct {
	users map[string]*biz.User
}

func NewUserRepo() biz.UserRepo {
	return &userRepo{
		users: map[string]*biz.User{
			"C001": {CitizenID: "C001", Name: "somchai", Email: "somchai@insurance.com"},
			"C002": {CitizenID: "C002", Name: "somsri", Email: "somsri@insurance.com"},
		},
	}
}

func (r *userRepo) FindByCitizenID(citizenID string) (*biz.User, error) {
	user, ok := r.users[citizenID]
	if !ok {
		return nil, fmt.Errorf("user %s not found", citizenID)
	}
	return user, nil
}
```

### A9. สร้าง internal/service/user.go

```go
package service

import (
	"context"

	"github.com/go-kratos/kratos/v2/errors"

	v1 "user-service/api/user/v1"
	"user-service/internal/biz"
)

type UserService struct {
	v1.UnimplementedUserServer
	uc *biz.UserUsecase
}

func NewUserService(uc *biz.UserUsecase) *UserService {
	return &UserService{uc: uc}
}

func (s *UserService) GetUser(ctx context.Context, req *v1.GetUserRequest) (*v1.GetUserReply, error) {
	user, err := s.uc.GetUser(req.CitizenId)
	if err != nil {
		return nil, errors.NotFound("USER_NOT_FOUND", err.Error())
	}
	return &v1.GetUserReply{
		CitizenId: user.CitizenID,
		Name:      user.Name,
		Email:     user.Email,
	}, nil
}
```

### A10. สร้าง internal/server/http.go

```go
package server

import (
	"github.com/go-kratos/kratos/v2/transport/http"

	v1 "user-service/api/user/v1"
	"user-service/internal/conf"
	"user-service/internal/service"
)

func NewHTTPServer(c *conf.Config, svc *service.UserService) *http.Server {
	srv := http.NewServer(
		http.Address(c.Server.HTTP.Addr),
	)
	v1.RegisterUserHTTPServer(srv, svc)
	return srv
}
```

### A11. สร้าง cmd/server/wire.go

```go
//go:build wireinject
// +build wireinject

package main

import (
	"github.com/go-kratos/kratos/v2"
	"github.com/google/wire"

	"user-service/internal/biz"
	"user-service/internal/conf"
	"user-service/internal/data"
	"user-service/internal/server"
	"user-service/internal/service"
)

func initApp(c *conf.Config) (*kratos.App, error) {
	wire.Build(
		data.NewUserRepo,
		biz.NewUserUsecase,
		service.NewUserService,
		server.NewHTTPServer,
		newApp,
	)
	return nil, nil
}
```

### A12. สร้าง cmd/server/main.go

```go
package main

import (
	"flag"

	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/config"
	"github.com/go-kratos/kratos/v2/config/file"
	"github.com/go-kratos/kratos/v2/transport/http"

	"user-service/internal/conf"
)

var configPath string

func init() {
	flag.StringVar(&configPath, "conf", "./configs", "config path")
}

func newApp(httpSrv *http.Server) *kratos.App {
	return kratos.New(
		kratos.Server(httpSrv),
	)
}

func main() {
	flag.Parse()

	c := config.New(
		config.WithSource(
			file.NewSource(configPath),
		),
	)
	if err := c.Load(); err != nil {
		panic(err)
	}

	var bc conf.Config
	if err := c.Scan(&bc); err != nil {
		panic(err)
	}

	app, err := initApp(&bc)
	if err != nil {
		panic(err)
	}

	if err := app.Run(); err != nil {
		panic(err)
	}
}
```

### A13. Generate Wire + Run

```bash
go mod tidy
cd cmd/server
wire
cd ../..
go run ./cmd/server/
```

### A14. ทดสอบ

```bash
curl http://127.0.0.1:8000/user/C001
# => {"citizen_id":"C001","name":"somchai","email":"somchai@insurance.com"}

curl http://127.0.0.1:8000/user/C999
# => {"code":404,"reason":"USER_NOT_FOUND","message":"user C999 not found"}
```

---

## Part B: Policy Service (port 8001)

### B1. สร้างโปรเจกต์

```bash
mkdir policy-service
cd policy-service
go mod init policy-service
```

### B2. สร้าง proto

```bash
kratos proto add api/policy/v1/policy.proto
```

แก้เนื้อหา:

```protobuf
syntax = "proto3";

package api.policy.v1;

import "google/api/annotations.proto";

option go_package = "policy-service/api/policy/v1;v1";

service Policy {
  rpc GetPolicies (GetPoliciesRequest) returns (GetPoliciesReply) {
    option (google.api.http) = {
      get: "/policies/{citizen_id}"
    };
  }
}

message GetPoliciesRequest {
  string citizen_id = 1;
}

message PolicyItem {
  string policy_number = 1;
  string type = 2;
  string status = 3;
}

message GetPoliciesReply {
  string citizen_id = 1;
  repeated PolicyItem policies = 2;
}
```

### B3. Generate

```bash
kratos proto client api/policy/v1/policy.proto
```

### B4. สร้าง configs/config.yaml

```yaml
server:
  http:
    addr: ":8001"
```

### B5. สร้าง internal/conf/conf.go

```go
package conf

type Config struct {
	Server ServerConfig
}

type ServerConfig struct {
	HTTP HTTPConfig
}

type HTTPConfig struct {
	Addr string
}
```

### B6. สร้าง internal/biz/model.go

```go
package biz

// PolicyInfo — entity เก็บข้อมูลกรมธรรม์
type PolicyInfo struct {
	PolicyNumber string
	Type         string
	Status       string
}
```

### B7. สร้าง internal/biz/policy.go

```go
package biz

import "fmt"

type PolicyRepo interface {
	FindByCitizenID(citizenID string) ([]*PolicyInfo, error)
}

type PolicyUsecase struct {
	repo PolicyRepo
}

func NewPolicyUsecase(repo PolicyRepo) *PolicyUsecase {
	return &PolicyUsecase{repo: repo}
}

func (uc *PolicyUsecase) GetPolicies(citizenID string) ([]*PolicyInfo, error) {
	policies, err := uc.repo.FindByCitizenID(citizenID)
	if err != nil {
		return nil, fmt.Errorf("policies for citizen %s not found", citizenID)
	}
	return policies, nil
}
```

### B8. สร้าง internal/data/policy.go

```go
package data

import (
	"fmt"
	"policy-service/internal/biz"
)

type policyRepo struct {
	policies map[string][]*biz.PolicyInfo
}

func NewPolicyRepo() biz.PolicyRepo {
	return &policyRepo{
		policies: map[string][]*biz.PolicyInfo{
			"C001": {
				{PolicyNumber: "POL-001", Type: "first-class", Status: "active"},
			},
			"C002": {
				{PolicyNumber: "POL-002", Type: "third-class", Status: "active"},
				{PolicyNumber: "POL-003", Type: "second-class", Status: "expired"},
			},
		},
	}
}

func (r *policyRepo) FindByCitizenID(citizenID string) ([]*biz.PolicyInfo, error) {
	policies, ok := r.policies[citizenID]
	if !ok {
		return nil, fmt.Errorf("policies for citizen %s not found", citizenID)
	}
	return policies, nil
}
```

### B9. สร้าง internal/service/policy.go

```go
package service

import (
	"context"

	"github.com/go-kratos/kratos/v2/errors"

	v1 "policy-service/api/policy/v1"
	"policy-service/internal/biz"
)

type PolicyService struct {
	v1.UnimplementedPolicyServer
	uc *biz.PolicyUsecase
}

func NewPolicyService(uc *biz.PolicyUsecase) *PolicyService {
	return &PolicyService{uc: uc}
}

func (s *PolicyService) GetPolicies(ctx context.Context, req *v1.GetPoliciesRequest) (*v1.GetPoliciesReply, error) {
	policies, err := s.uc.GetPolicies(req.CitizenId)
	if err != nil {
		return nil, errors.NotFound("POLICY_NOT_FOUND", err.Error())
	}

	var items []*v1.PolicyItem
	for _, p := range policies {
		items = append(items, &v1.PolicyItem{
			PolicyNumber: p.PolicyNumber,
			Type:         p.Type,
			Status:       p.Status,
		})
	}

	return &v1.GetPoliciesReply{
		CitizenId: req.CitizenId,
		Policies:  items,
	}, nil
}
```

### B10. สร้าง internal/server/http.go

```go
package server

import (
	"github.com/go-kratos/kratos/v2/transport/http"

	v1 "policy-service/api/policy/v1"
	"policy-service/internal/conf"
	"policy-service/internal/service"
)

func NewHTTPServer(c *conf.Config, svc *service.PolicyService) *http.Server {
	srv := http.NewServer(
		http.Address(c.Server.HTTP.Addr),
	)
	v1.RegisterPolicyHTTPServer(srv, svc)
	return srv
}
```

### B11. สร้าง cmd/server/wire.go

```go
//go:build wireinject
// +build wireinject

package main

import (
	"github.com/go-kratos/kratos/v2"
	"github.com/google/wire"

	"policy-service/internal/biz"
	"policy-service/internal/conf"
	"policy-service/internal/data"
	"policy-service/internal/server"
	"policy-service/internal/service"
)

func initApp(c *conf.Config) (*kratos.App, error) {
	wire.Build(
		data.NewPolicyRepo,
		biz.NewPolicyUsecase,
		service.NewPolicyService,
		server.NewHTTPServer,
		newApp,
	)
	return nil, nil
}
```

### B12. สร้าง cmd/server/main.go

```go
package main

import (
	"flag"

	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/config"
	"github.com/go-kratos/kratos/v2/config/file"
	"github.com/go-kratos/kratos/v2/transport/http"

	"policy-service/internal/conf"
)

var configPath string

func init() {
	flag.StringVar(&configPath, "conf", "./configs", "config path")
}

func newApp(httpSrv *http.Server) *kratos.App {
	return kratos.New(
		kratos.Server(httpSrv),
	)
}

func main() {
	flag.Parse()

	c := config.New(
		config.WithSource(
			file.NewSource(configPath),
		),
	)
	if err := c.Load(); err != nil {
		panic(err)
	}

	var bc conf.Config
	if err := c.Scan(&bc); err != nil {
		panic(err)
	}

	app, err := initApp(&bc)
	if err != nil {
		panic(err)
	}

	if err := app.Run(); err != nil {
		panic(err)
	}
}
```

### B13. Generate Wire + Run

```bash
go mod tidy
cd cmd/server
wire
cd ../..
go run ./cmd/server/
```

### B14. ทดสอบ

```bash
curl http://127.0.0.1:8001/policies/C001
# => {"citizen_id":"C001","policies":[{"policy_number":"POL-001","type":"first-class","status":"active"}]}

curl http://127.0.0.1:8001/policies/C002
# => {"citizen_id":"C002","policies":[{"policy_number":"POL-002","type":"third-class","status":"active"},{"policy_number":"POL-003","type":"second-class","status":"expired"}]}

curl http://127.0.0.1:8001/policies/C999
# => {"code":404,"reason":"POLICY_NOT_FOUND","message":"policies for citizen C999 not found"}
```

---

## Part C: Temporal Worker

### C1. สร้างโปรเจกต์

```bash
mkdir temporal-worker
cd temporal-worker
go mod init temporal-worker
```

### C2. ติดตั้ง dependencies

```bash
go get go.temporal.io/sdk
go mod tidy
```

### C3. สร้าง model/model.go

```go
package model

// UserInfo — ข้อมูล user ที่ได้จาก user-service
type UserInfo struct {
	CitizenID string `json:"citizen_id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
}

// PolicyItem — ข้อมูล policy 1 รายการ
type PolicyItem struct {
	PolicyNumber string `json:"policy_number"`
	Type         string `json:"type"`
	Status       string `json:"status"`
}

// PoliciesInfo — ข้อมูล policies ที่ได้จาก policy-service
type PoliciesInfo struct {
	CitizenID string       `json:"citizen_id"`
	Policies  []PolicyItem `json:"policies"`
}

// UserWithPolicies — ผลลัพธ์รวม user + policies
type UserWithPolicies struct {
	User     UserInfo     `json:"user"`
	Policies []PolicyItem `json:"policies"`
}
```

### C4. สร้าง activity/activities.go

```go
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
```

### C5. สร้าง workflow/get_user_policy.go

```go
package workflow

import (
	"time"

	"go.temporal.io/sdk/workflow"

	"temporal-worker/activity"
	"temporal-worker/model"
)

// GetUserWithPolicies — Workflow: เรียก user + policies แล้วรวมผลลัพธ์
func GetUserWithPolicies(ctx workflow.Context, citizenID string) (*model.UserWithPolicies, error) {
	actCtx := workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 10 * time.Second,
	})

	// Activity 1: ดึงข้อมูล user
	var user *model.UserInfo
	err := workflow.ExecuteActivity(actCtx, activity.FetchUser, citizenID).Get(ctx, &user)
	if err != nil {
		return nil, err
	}

	// Activity 2: ดึงข้อมูล policies
	var policiesInfo *model.PoliciesInfo
	err = workflow.ExecuteActivity(actCtx, activity.FetchPolicies, citizenID).Get(ctx, &policiesInfo)
	if err != nil {
		return nil, err
	}

	// รวมผลลัพธ์
	return &model.UserWithPolicies{
		User:     *user,
		Policies: policiesInfo.Policies,
	}, nil
}
```

### C6. สร้าง worker/main.go

```go
package main

import (
	"log"

	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"

	"temporal-worker/activity"
	wf "temporal-worker/workflow"
)

func main() {
	c, err := client.Dial(client.Options{})
	if err != nil {
		log.Fatalln("Unable to create Temporal client:", err)
	}
	defer c.Close()

	w := worker.New(c, "user-policy-task-queue", worker.Options{})

	w.RegisterWorkflow(wf.GetUserWithPolicies)
	w.RegisterActivity(activity.FetchUser)
	w.RegisterActivity(activity.FetchPolicies)

	log.Println("Worker started, listening on task queue: user-policy-task-queue")
	if err := w.Run(worker.InterruptCh()); err != nil {
		log.Fatalln("Unable to start Worker:", err)
	}
}
```

### C7. สร้าง start/main.go

```go
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"go.temporal.io/sdk/client"

	"temporal-worker/model"
	wf "temporal-worker/workflow"
)

func main() {
	c, err := client.Dial(client.Options{})
	if err != nil {
		log.Fatalln("Unable to create Temporal client:", err)
	}
	defer c.Close()

	options := client.StartWorkflowOptions{
		TaskQueue: "user-policy-task-queue",
	}

	// ใช้ citizen_id ของ somsri (มี 2 policies)
	we, err := c.ExecuteWorkflow(context.Background(), options, wf.GetUserWithPolicies, "C002")
	if err != nil {
		log.Fatalln("Unable to start Workflow:", err)
	}

	log.Printf("Started Workflow: ID=%s, RunID=%s\n", we.GetID(), we.GetRunID())

	var result model.UserWithPolicies
	if err := we.Get(context.Background(), &result); err != nil {
		log.Fatalln("Workflow failed:", err)
	}

	data, _ := json.MarshalIndent(result, "", "  ")
	fmt.Println(string(data))
}
```

---

## Part D: เพิ่ม Endpoint ใน user-service ให้ start workflow

> ตอนนี้ `start/main.go` เป็นแค่ตัวทดสอบ ในงานจริง user-service จะเป็นตัว start workflow เอง
> เพื่อให้ client เรียก API เดียวแล้วได้ผลลัพธ์กลับมา

### D1. เพิ่ม rpc ใน user-service proto

แก้ `user-service/api/user/v1/user.proto` เพิ่ม:

```protobuf
service User {
  rpc GetUser (GetUserRequest) returns (GetUserReply) {
    option (google.api.http) = {
      get: "/user/{citizen_id}"
    };
  }

  // เพิ่มใหม่: ดึง user + policies ผ่าน Temporal workflow
  rpc GetUserWithPolicies (GetUserWithPoliciesRequest) returns (GetUserWithPoliciesReply) {
    option (google.api.http) = {
      get: "/user/{citizen_id}/policies"
    };
  }
}

// เพิ่มใหม่
message GetUserWithPoliciesRequest {
  string citizen_id = 1;
}

message PolicyItem {
  string policy_number = 1;
  string type = 2;
  string status = 3;
}

message GetUserWithPoliciesReply {
  string citizen_id = 1;
  string name = 2;
  string email = 3;
  repeated PolicyItem policies = 4;
}
```

### D2. Generate

```bash
cd user-service
kratos proto client api/user/v1/user.proto
```

### D3. เพิ่ม Temporal SDK ใน user-service

```bash
cd user-service
go get go.temporal.io/sdk
```

### D4. แก้ internal/service/user.go

เพิ่ม method `GetUserWithPolicies` ที่ start workflow แล้วรอผล:

```go
package service

import (
	"context"

	"github.com/go-kratos/kratos/v2/errors"
	"go.temporal.io/sdk/client"

	v1 "user-service/api/user/v1"
	"user-service/internal/biz"
)

type UserService struct {
	v1.UnimplementedUserServer
	uc             *biz.UserUsecase
	temporalClient client.Client
}

func NewUserService(uc *biz.UserUsecase, tc client.Client) *UserService {
	return &UserService{uc: uc, temporalClient: tc}
}

func (s *UserService) GetUser(ctx context.Context, req *v1.GetUserRequest) (*v1.GetUserReply, error) {
	user, err := s.uc.GetUser(req.CitizenId)
	if err != nil {
		return nil, errors.NotFound("USER_NOT_FOUND", err.Error())
	}
	return &v1.GetUserReply{
		CitizenId: user.CitizenID,
		Name:      user.Name,
		Email:     user.Email,
	}, nil
}

func (s *UserService) GetUserWithPolicies(ctx context.Context, req *v1.GetUserWithPoliciesRequest) (*v1.GetUserWithPoliciesReply, error) {
	// Start Temporal Workflow
	options := client.StartWorkflowOptions{
		TaskQueue: "user-policy-task-queue",
	}

	// workflow function name ต้องตรงกับที่ register ใน worker
	we, err := s.temporalClient.ExecuteWorkflow(ctx, options, "GetUserWithPolicies", req.CitizenId)
	if err != nil {
		return nil, errors.Internal("WORKFLOW_START_FAILED", err.Error())
	}

	// รอผลลัพธ์จาก workflow
	var result struct {
		User struct {
			CitizenID string `json:"citizenId"`
			Name      string `json:"name"`
			Email     string `json:"email"`
		} `json:"user"`
		Policies []struct {
			PolicyNumber string `json:"policyNumber"`
			Type         string `json:"type"`
			Status       string `json:"status"`
		} `json:"policies"`
	}

	if err := we.Get(ctx, &result); err != nil {
		return nil, errors.Internal("WORKFLOW_FAILED", err.Error())
	}

	// แปลงเป็น proto response
	var policies []*v1.PolicyItem
	for _, p := range result.Policies {
		policies = append(policies, &v1.PolicyItem{
			PolicyNumber: p.PolicyNumber,
			Type:         p.Type,
			Status:       p.Status,
		})
	}

	return &v1.GetUserWithPoliciesReply{
		CitizenId: result.User.CitizenID,
		Name:      result.User.Name,
		Email:     result.User.Email,
		Policies:  policies,
	}, nil
}
```

### D5. แก้ cmd/server/wire.go — เพิ่ม Temporal client

เปลี่ยน `initApp` ให้รับ `client.Client` เพิ่ม:

```go
//go:build wireinject
// +build wireinject

package main

import (
	"github.com/go-kratos/kratos/v2"
	"github.com/google/wire"
	"go.temporal.io/sdk/client"

	"user-service/internal/biz"
	"user-service/internal/conf"
	"user-service/internal/data"
	"user-service/internal/server"
	"user-service/internal/service"
)

func initApp(c *conf.Config, tc client.Client) (*kratos.App, error) {
	wire.Build(
		data.NewUserRepo,
		biz.NewUserUsecase,
		service.NewUserService,
		server.NewHTTPServer,
		newApp,
	)
	return nil, nil
}
```

### D6. แก้ cmd/server/main.go — สร้าง Temporal client แล้วส่งเข้า initApp

```go
package main

import (
	"flag"

	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/config"
	"github.com/go-kratos/kratos/v2/config/file"
	"github.com/go-kratos/kratos/v2/transport/http"
	"go.temporal.io/sdk/client"

	"user-service/internal/conf"
)

var configPath string

func init() {
	flag.StringVar(&configPath, "conf", "./configs", "config path")
}

func newApp(httpSrv *http.Server) *kratos.App {
	return kratos.New(
		kratos.Server(httpSrv),
	)
}

func main() {
	flag.Parse()

	// โหลด config
	c := config.New(
		config.WithSource(
			file.NewSource(configPath),
		),
	)
	if err := c.Load(); err != nil {
		panic(err)
	}
	var bc conf.Config
	if err := c.Scan(&bc); err != nil {
		panic(err)
	}

	// สร้าง Temporal client
	temporalClient, err := client.Dial(client.Options{})
	if err != nil {
		panic("failed to connect Temporal: " + err.Error())
	}
	defer temporalClient.Close()

	// Wire สร้าง app ให้ (ส่ง temporalClient เข้าไปด้วย)
	app, err := initApp(&bc, temporalClient)
	if err != nil {
		panic(err)
	}

	if err := app.Run(); err != nil {
		panic(err)
	}
}
```

### D7. แก้ internal/service/user.go — รับ Temporal client

`NewUserService` รับ `client.Client` เพิ่ม:

```go
func NewUserService(uc *biz.UserUsecase, tc client.Client) *UserService {
	return &UserService{uc: uc, temporalClient: tc}
}
```

Wire จะเห็นว่า `NewUserService` ต้องการ `client.Client` → มันจะเอา `tc` ที่ส่งเข้า `initApp` มาใส่ให้อัตโนมัติ

### D8. Generate Wire

```bash
cd cmd/server
wire
cd ../..
```

### D9. Run + ทดสอบ

```bash
go mod tidy
go run ./cmd/server/
```

```bash
curl http://127.0.0.1:8000/user/C002/policies
```

### D6. ทดสอบ

```bash
curl http://127.0.0.1:8000/user/C002/policies
```

ผลลัพธ์:
```json
{
  "citizen_id": "C002",
  "name": "somsri",
  "email": "somsri@insurance.com",
  "policies": [
    {"policy_number": "POL-002", "type": "third-class", "status": "active"},
    {"policy_number": "POL-003", "type": "second-class", "status": "expired"}
  ]
}
```

> ตอนนี้ client เรียก API เดียว (`/user/C002/policies`) แล้วได้ทุกอย่างกลับมา
> ไม่ต้องใช้ `start/main.go` อีกแล้ว

---

## วิธีรัน (5 terminals)

```
Terminal 1: temporal server start-dev
Terminal 2: cd user-service && go run ./cmd/server/
Terminal 3: cd policy-service && go run ./cmd/server/
Terminal 4: cd temporal-worker && go run worker/main.go
Terminal 5: cd temporal-worker && go run start/main.go
```

## ผลลัพธ์ที่คาดหวัง (Terminal 5)

```json
{
  "user": {
    "citizen_id": "C002",
    "name": "somsri",
    "email": "somsri@insurance.com"
  },
  "policies": [
    {
      "policy_number": "POL-002",
      "type": "third-class",
      "status": "active"
    },
    {
      "policy_number": "POL-003",
      "type": "second-class",
      "status": "expired"
    }
  ]
}
```

---

## สรุป

| ตัว | หน้าที่ |
|-----|---------|
| user-service | Kratos HTTP API สำหรับ user |
| policy-service | Kratos HTTP API สำหรับ policy |
| temporal-worker | รัน workflow + activity (เรียก 2 services) |
| start/main.go | trigger workflow (จำลอง client) |
| Temporal Server | จัดการ workflow state, retry, timeout |

## ข้อดีของ Temporal ที่ได้

| ปัญหา | Temporal แก้ให้ |
|--------|----------------|
| policy-service ล่ม | retry activity อัตโนมัติ |
| network timeout | retry + backoff |
| ต้องการดู history | Temporal Web UI |
| flow ซับซ้อนขึ้น | เพิ่ม activity ใน workflow ได้เลย |
