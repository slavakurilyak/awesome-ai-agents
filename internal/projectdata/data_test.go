package projectdata

import (
	"encoding/json"
	"testing"
)

func TestValidateAcceptsZeroStarProjectWithVerifiableLink(t *testing.T) {
	description := "An agent with observable behavior."
	d := Data{Agents: []Project{{
		ID:      "new-agent-12345678",
		Project: "New Agent", ProjectDescription: &description, HasPublicRepository: true,
		Categories: []string{"AI Agents"}, Sources: []Source{{Source: "github", SourceURL: "https://github.com/example/new-agent", RepositoryStatus: "active", RepositoryCheckedAt: "2026-09-24T12:00:00Z"}},
	}}}
	if err := Validate(d); err != nil {
		t.Fatalf("Validate() rejected a valid zero-star project: %v", err)
	}
}

func TestValidateRejectsMissingDescription(t *testing.T) {
	d := Data{Agents: []Project{{
		ID:      "missing-description-12345678",
		Project: "Missing Description", Categories: []string{"AI Agents"},
		Sources: []Source{{Source: "website", SourceURL: "https://example.com"}},
	}}}
	if err := Validate(d); err == nil {
		t.Fatal("Validate() accepted a project without a description")
	}
}

func TestRenderingKeepsProjectsWithUnavailableRepositories(t *testing.T) {
	description := "An agent with observable behavior."
	d := Data{Agents: []Project{{
		ID: "example-12345678", Project: "Example", ProjectDescription: &description,
		HasPublicRepository: true, Categories: []string{"AI Agents"},
		Sources: []Source{{
			Source: "github", SourceURL: "https://github.com/example/agent",
			RepositoryCheckedAt: "2026-12-03T12:00:00Z", RepositoryStatus: "not_found",
		}},
	}}}
	if err := validate(d, renderingValidation); err != nil {
		t.Fatalf("rendering rejected an existing project with an unavailable repository: %v", err)
	}
	if err := Validate(d); err == nil {
		t.Fatal("eligibility validation accepted an unavailable repository")
	}
}

func TestCatalogRetainsOnlyExplicitUnavailableProjects(t *testing.T) {
	description := "An agent with observable behavior."
	for id, retained := range retainedUnavailable {
		t.Run(retained.name, func(t *testing.T) {
			project := Project{
				ID: id, Project: retained.name, ProjectDescription: &description,
				HasPublicRepository: true, Categories: []string{"AI Agents"},
				Sources: []Source{{Source: "github", SourceURL: retained.repository, RepositoryCheckedAt: "2026-12-03T12:00:00Z", RepositoryStatus: "not_found"}},
			}
			data := Data{Agents: []Project{project}}
			if err := ValidateCatalog(data); err != nil {
				t.Fatalf("retained project rejected: %v", err)
			}
			if err := Validate(data); err == nil {
				t.Fatal("strict eligibility accepted a retained unavailable project")
			}
			for _, mutate := range []func(*Project){
				func(p *Project) { p.ID = "new-project-12345678" },
				func(p *Project) { p.Project = "New Project" },
				func(p *Project) { p.Sources[0].SourceURL = "https://github.com/example/new-project" },
				func(p *Project) { p.Sources[0].RepositoryCheckedAt = "" },
			} {
				changed := project
				changed.Sources = append([]Source(nil), project.Sources...)
				mutate(&changed)
				if err := ValidateCatalog(Data{Agents: []Project{changed}}); err == nil {
					t.Fatalf("catalog accepted an altered unavailable project: %+v", changed)
				}
			}
			project.Sources[0].RepositoryStatus = "check_failed"
			if err := ValidateCatalog(Data{Agents: []Project{project}}); err != nil {
				t.Fatalf("retained project rejected after failed check: %v", err)
			}
		})
	}
}

func TestValidateRejectsUnverifiableSourceURL(t *testing.T) {
	description := "A project description."
	d := Data{Agents: []Project{{
		ID:      "bad-link-12345678",
		Project: "Bad Link", ProjectDescription: &description, Categories: []string{"AI Agents"},
		Sources: []Source{{Source: "website", SourceURL: "not a URL"}},
	}}}
	if err := Validate(d); err == nil {
		t.Fatal("Validate() accepted an invalid source URL")
	}
}

func TestNewProjectIDIsStableAcrossRepositoryOwnerChanges(t *testing.T) {
	p := Project{Project: "Example Agent", Sources: []Source{{SourceURL: "https://github.com/Founder/example"}}}
	if !EnsureProjectID(&p) {
		t.Fatal("expected an ID to be assigned")
	}
	id := p.ID
	p.Sources[0].SourceURL = "https://github.com/Company/example"
	if EnsureProjectID(&p) || p.ID != id {
		t.Fatal("an existing project ID should be retained after an owner transfer")
	}
}

func TestProjectUnmarshalAcceptsLegacyPublicRepositoryKey(t *testing.T) {
	var legacy, current Project
	if err := json.Unmarshal([]byte(`{"project":"A","project_is_open_source":true}`), &legacy); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(`{"project":"B","has_public_repository":true}`), &current); err != nil {
		t.Fatal(err)
	}
	if !legacy.HasPublicRepository || !current.HasPublicRepository {
		t.Fatalf("legacy=%v current=%v, want both true", legacy.HasPublicRepository, current.HasPublicRepository)
	}
}
