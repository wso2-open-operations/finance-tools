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

// prefixHR is an HR entity that, like the real one, matches the start of the work email only.
type prefixHR struct {
	hrentity.Client
	people  []hrentity.Employee
	queries []string
}

func (h *prefixHR) SearchEmployees(_ context.Context, search string, _ []string, limit int) ([]hrentity.Employee, error) {
	h.queries = append(h.queries, search)
	var out []hrentity.Employee
	for _, e := range h.people {
		if strings.HasPrefix(strings.ToLower(e.WorkEmail), strings.ToLower(search)) && len(out) < limit {
			out = append(out, e)
		}
	}
	return out, nil
}

func peopleHR() *prefixHR {
	return &prefixHR{people: []hrentity.Employee{
		{WorkEmail: "nimsara@wso2.com", FirstName: "Nimsara", LastName: "Fernando"},
		{WorkEmail: "nimsaraa@wso2.com", FirstName: "Nimsara", LastName: "Alutgedara"},
		{WorkEmail: "fernandok@wso2.com", FirstName: "Kasun", LastName: "Fernando"},
		{WorkEmail: "perera@wso2.com", FirstName: "Dilan", LastName: "Perera"},
	}}
}

func emailsOf(t *testing.T, s *referenceService, search string) []string {
	t.Helper()
	got, err := s.Employees(context.Background(), search, 20)
	if err != nil {
		t.Fatalf("Employees(%q): %v", search, err)
	}
	out := make([]string, 0, len(got))
	for _, e := range got {
		out = append(out, e.Email)
	}
	return out
}

// A full name finds the person even though no work email starts with it (HR matches email prefixes only).
func TestEmployees_AFullNameFindsThePerson(t *testing.T) {
	s := &referenceService{hr: peopleHR()}
	if got := emailsOf(t, s, "Nimsara Fernando"); strings.Join(got, ",") != "nimsara@wso2.com" {
		t.Fatalf("got %v, want only nimsara@wso2.com", got)
	}
	// Surname first, and an email that starts with the surname, work too.
	if got := emailsOf(t, s, "fernando kasun"); strings.Join(got, ",") != "fernandok@wso2.com" {
		t.Fatalf("got %v, want only fernandok@wso2.com", got)
	}
}

// One word keeps the HR search as it is: one query, email prefix.
func TestEmployees_OneWordIsSentAsItIs(t *testing.T) {
	hr := peopleHR()
	s := &referenceService{hr: hr}
	if got := emailsOf(t, s, "nimsara"); len(got) != 2 {
		t.Fatalf("got %v, want both Nimsaras", got)
	}
	if len(hr.queries) != 1 || hr.queries[0] != "nimsara" {
		t.Fatalf("queries = %v", hr.queries)
	}
}

// Every word must match, and a person found by two words is listed once.
func TestEmployees_EveryWordMustMatchAndNoDuplicates(t *testing.T) {
	s := &referenceService{hr: peopleHR()}
	if got := emailsOf(t, s, "nimsara perera"); len(got) != 0 {
		t.Fatalf("got %v, want nobody", got)
	}
	if got := emailsOf(t, s, "nimsara nimsara"); len(got) != 2 {
		t.Fatalf("got %v, want the two Nimsaras once each", got)
	}
}
