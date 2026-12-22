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
	"strings"
	"testing"

	"github.com/wso2-open-operations/finance-tools/apps/engagement-app/backend/internal/clients/hrentity"
)

// searchHR answers like HR: it returns the people whose work email contains
// the term, and records every term and limit it was asked for.
type searchHR struct {
	hrentity.Client
	people []hrentity.Employee
	terms  []string
	limits []int
}

// SearchEmployees returns the people whose work email contains term.
func (h *searchHR) SearchEmployees(_ context.Context, term string, _ []string, limit int) ([]hrentity.Employee, error) {
	h.terms, h.limits = append(h.terms, term), append(h.limits, limit)
	var out []hrentity.Employee
	for _, p := range h.people {
		if strings.Contains(strings.ToLower(p.WorkEmail), term) {
			out = append(out, p)
		}
	}
	return out, nil
}

// TestReferenceEmployees_FullNameSearch checks a full name finds the person
// even when only one word is in the email, and one word behaves as before.
func TestReferenceEmployees_FullNameSearch(t *testing.T) {
	hr := &searchHR{people: []hrentity.Employee{
		{WorkEmail: "jane.doe@wso2.com", FirstName: "Jane", LastName: "Doe"},
		{WorkEmail: "jane.smith@wso2.com", FirstName: "Jane", LastName: "Smith"},
		{WorkEmail: "johnf@wso2.com", FirstName: "John", LastName: "Fernando"},
	}}
	s := NewReferenceService(nil, nil, hr)
	ctx := context.Background()

	got, err := s.Employees(ctx, "Jane  doe", 20)
	if err != nil || len(got) != 1 || got[0].Email != "jane.doe@wso2.com" {
		t.Fatalf("full name = %+v, %v", got, err)
	}
	if len(hr.terms) != 2 || hr.limits[0] != referenceEmployeeFetchLimit {
		t.Errorf("HR asked %v with limits %v; want one query per word at the fetch limit", hr.terms, hr.limits)
	}

	// "fernando" is not in the email, "john" is: HR still finds the person.
	got, err = s.Employees(ctx, "john fernando", 20)
	if err != nil || len(got) != 1 || got[0].Email != "johnf@wso2.com" {
		t.Fatalf("name not in email = %+v, %v", got, err)
	}

	// "co" is only in the domain, so it must not match.
	if got, _ = s.Employees(ctx, "jane co", 20); len(got) != 0 {
		t.Errorf("domain match = %+v; want none", got)
	}

	hr.terms, hr.limits = nil, nil
	got, err = s.Employees(ctx, "jane", 20)
	if err != nil || len(got) != 2 || len(hr.terms) != 1 || hr.terms[0] != "jane" || hr.limits[0] != 20 {
		t.Fatalf("one word = %+v, %v (terms %v, limits %v); want HR's answer unchanged", got, err, hr.terms, hr.limits)
	}

	got, err = s.Employees(ctx, "jane smith", 1)
	if err != nil || len(got) != 1 || got[0].Email != "jane.smith@wso2.com" {
		t.Fatalf("limit = %+v, %v", got, err)
	}

	if _, err = s.Employees(ctx, "a b", 20); err == nil {
		t.Error("a search with no word of 2 characters should be rejected")
	}

	if _, err = s.Employees(ctx, "aa bb cc dd ee ff", 20); err == nil {
		t.Error("more than 5 different words should be rejected")
	}
	hr.terms = nil
	if _, err = s.Employees(ctx, "jane jane jane doe", 20); err != nil || len(hr.terms) != 2 {
		t.Errorf("repeated words: err %v, HR terms %v; want 2 queries", err, hr.terms)
	}

	hr.terms = nil
	if _, err = s.Employees(ctx, strings.Repeat("a", 101), 20); err == nil || len(hr.terms) != 0 {
		t.Errorf("a search over 100 characters: err %v, HR terms %v; want a rejection without calling HR", err, hr.terms)
	}
}
