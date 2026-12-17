/*
 * Copyright (c) 2026, Choreo Labs LLC. (https://choreolabs.com).
 *
 * Choreo Labs licenses this file to you under the Apache License,
 * Version 2.0 (the "License"); you may not use this file except
 * in compliance with the License.
 * You may obtain a copy of the License at
 *
 * http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing,
 * software distributed under the License is distributed on an
 * "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
 * KIND, either express or implied.  See the License for the
 * specific language governing permissions and limitations
 * under the License.
 */

package service

import (
	"log/slog"
	"testing"

	"github.com/wso2/api-platform/platform-api/config"
	"github.com/wso2/api-platform/platform-api/internal/model"
	"github.com/wso2/api-platform/platform-api/internal/repository"
)

// pagingMCPRepo answers a project listing with a fixed set, the way the SQL repository does:
// it has no LIMIT/OFFSET of its own for a project.
type pagingMCPRepo struct {
	repository.MCPProxyRepository
	proxies []*model.MCPProxy
}

func (m *pagingMCPRepo) ListByProject(orgUUID, projectUUID string) ([]*model.MCPProxy, error) {
	return m.proxies, nil
}

func (m *pagingMCPRepo) CountByProject(orgUUID, projectUUID string) (int, error) {
	return len(m.proxies), nil
}

// A project listing reports limit and offset in its pagination block, so it has to apply
// them. The repository returns the whole collection for a project, and the service passed
// that straight through: every page came back with every proxy, and count was the size of the
// collection rather than the size of the page.
func TestMCPProxyListByProjectAppliesTheRequestedWindow(t *testing.T) {
	proxies := []*model.MCPProxy{
		{UUID: "u1", Handle: "mcp-1", Name: "MCP 1", Version: "v1.0", OrganizationUUID: "org-1"},
		{UUID: "u2", Handle: "mcp-2", Name: "MCP 2", Version: "v1.0", OrganizationUUID: "org-1"},
		{UUID: "u3", Handle: "mcp-3", Name: "MCP 3", Version: "v1.0", OrganizationUUID: "org-1"},
	}
	repo := &pagingMCPRepo{proxies: proxies}
	projectRepo := &mockProjectRepo{project: &model.Project{ID: "project-uuid", Handle: "default-project", OrganizationID: "org-1"}}
	svc := NewMCPProxyService(repo, projectRepo, nil, nil, nil, slog.Default(), &noopAuditRepo{}, &config.Server{}, newTestIdentityService())

	resp, err := svc.ListByProject("org-1", "default-project", 1, 1)
	if err != nil {
		t.Fatalf("ListByProject failed: %v", err)
	}
	if len(resp.List) != 1 {
		t.Fatalf("page returned %d items, want 1", len(resp.List))
	}
	if resp.Count != 1 {
		t.Errorf("count = %d, want 1 (the size of the page)", resp.Count)
	}
	if resp.Pagination.Total != 3 {
		t.Errorf("pagination.total = %d, want 3 (the size of the collection)", resp.Pagination.Total)
	}
	if resp.Pagination.Limit != 1 || resp.Pagination.Offset != 1 {
		t.Errorf("pagination limit/offset = %d/%d, want 1/1", resp.Pagination.Limit, resp.Pagination.Offset)
	}
}
