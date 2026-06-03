package model

// UserInfo — ข้อมูล user ที่ได้จาก user-service
type UserInfo struct {
	CitizenID string `json:"citizenId"`
	Name      string `json:"name"`
	Email     string `json:"email"`
}

// PolicyItem — ข้อมูล policy 1 รายการ
type PolicyItem struct {
	PolicyNumber string `json:"policyNumber"`
	Type         string `json:"type"`
	Status       string `json:"status"`
}

// PoliciesInfo — ข้อมูล policies ที่ได้จาก policy-service
type PoliciesInfo struct {
	CitizenID string       `json:"citizenId"`
	Policies  []PolicyItem `json:"policies"`
}

// UserWithPolicies — ผลลัพธ์รวม user + policies
type UserWithPolicies struct {
	User     UserInfo     `json:"user"`
	Policies []PolicyItem `json:"policies"`
}
