// Copyright (c) 2026 WSO2 LLC. (https://www.wso2.com).
//
// WSO2 LLC. licenses this file to you under the Apache License,
// Version 2.0 (the "License"); you may not use this file except
// in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing,
// software distributed under the License is distributed on an
// "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
// KIND, either express or implied. See the License for the
// specific language governing permissions and limitations
// under the License.

package service

import (
	"context"
	"testing"

	"github.com/wso2-open-operations/finance-tools/apps/engagement-app/backend/internal/clients/hrentity"
)

// searchHR answers every search with its people and records the term and limit.
type searchHR struct {
	hrentity.Client
	people []hrentity.Employee
	term   string
	limit  int
}

func (h *searchHR) SearchEmployees(_ context.Context, term string, _ []string, limit int) ([]hrentity.Employee, error) {
	h.term, h.limit = term, limit
	return h.people, nil
}

func TestReferenceEmployees_FullNameSearch(t *testing.T) {
	hr := &searchHR{people: []hrentity.Employee{
		{WorkEmail: "jane.doe@wso2.com", FirstName: "Jane", LastName: "Doe"},
		{WorkEmail: "jane.smith@wso2.com", FirstName: "Jane", LastName: "Smith"},
		{WorkEmail: "j.rodriguez@wso2.com", FirstName: "Janelle", LastName: "Rodriguez"},
	}}
	s := NewReferenceService(nil, nil, hr)

	got, err := s.Employees(context.Background(), "Jane  doe", 20)
	if err != nil || len(got) != 1 || got[0].Email != "jane.doe@wso2.com" {
		t.Fatalf("full name = %+v, %v", got, err)
	}
	if hr.term != "jane" || hr.limit != referenceEmployeeFetchLimit {
		t.Errorf("HR asked for %q, limit %d; want the longest word and the fetch limit", hr.term, hr.limit)
	}

	got, err = s.Employees(context.Background(), "jane", 20)
	if err != nil || len(got) != 3 || hr.term != "jane" || hr.limit != 20 {
		t.Fatalf("one word = %+v, %v (term %q, limit %d); want HR's answer unchanged", got, err, hr.term, hr.limit)
	}

	got, err = s.Employees(context.Background(), "jane smith", 1)
	if err != nil || len(got) != 1 || got[0].Email != "jane.smith@wso2.com" {
		t.Fatalf("limit = %+v, %v", got, err)
	}
}
