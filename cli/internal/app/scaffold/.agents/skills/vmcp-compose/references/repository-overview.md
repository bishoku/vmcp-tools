# Repository overview example

Suppose the user asks for a repository overview built from Bitbucket, Sonar
and Jira. Start with their requested format. The names and schemas below are
fictional. Discover the equivalents in the selected vMCP context.

## Resolve ambiguities

Suppose the requested output has `repository`, `qualityGate` and `openIssues`.
Inspect the catalog before asking. If the repository response contains no
cross-system identifiers, a useful question is “How do we map a repository to
the Sonar key and Jira project? Should callers supply those keys or is there
a mapping operation?” If the issue endpoint returns pages, determine whether
the requested count means the server total or a filtered subset.

Suppose the user confirms the repository provides both keys, Jira returns the
total open issue count and every source is required. Use this call plan.

| Alias | Illustrative source | Input | Needed result |
|---|---|---|---|
| repository | bitbucket / getRepository | slug | name, sonarKey, jiraKey |
| quality | sonar / getGate | repository.sonarKey | status |
| issues | jira / countOpen | repository.jiraKey | total |

Run the repository call first. Both remaining calls can run together after
validating the keys. If the user wants partial output, define how to represent
unavailable fields and isolate failures accordingly.

```sh
vmcp-tools composite-rest tool add overview --non-interactive
vmcp-tools composite-rest dependency add repository --upstream bitbucket --operation getRepository --tool overview --non-interactive
vmcp-tools composite-rest dependency add quality --upstream sonar --operation getGate --tool overview --non-interactive
vmcp-tools composite-rest dependency add issues --upstream jira --operation countOpen --tool overview --non-interactive
```

Inspect generated types before adapting this example. Here all fields are
required. Use your own module path in imports. This example uses example.org/summary. Set the overview description in vmcp.yaml.

```go
package overview

import (
    "errors"
    "example.org/summary/internal/gen/dependencies/repository"
    "example.org/summary/internal/gen/dependencies/quality"
    "example.org/summary/internal/gen/dependencies/issues"

    "github.com/bishoku/vmcp-tools/sdk"
)

type Input struct {
    Slug string `json:"slug" description:"Repository slug"`
}

type Output struct {
    Repository  string `json:"repository"`
    QualityGate string `json:"qualityGate"`
    OpenIssues  int64  `json:"openIssues"`
}

// Handle combines three providers.
func Handle(c sdk.Context, in Input) (Output, error) {
    repo, err := repository.Call(c, repository.Input{Slug: in.Slug})
    if err != nil {
        return Output{}, err
    }
    if repo.SonarKey == "" || repo.JiraKey == "" {
        return Output{}, errors.New("missing repository project mapping")
    }
    var gate quality.Output
    var counts issues.Output
    err = c.Parallel(
        quality.Request(quality.Input{Key: repo.SonarKey}, &gate),
        issues.Request(issues.Input{Project: repo.JiraKey}, &counts),
    )
    if err != nil {
        return Output{}, err
    }
    return Output{
        Repository: repo.Name, QualityGate: gate.Status, OpenIssues: counts.Total,
    }, nil
}
```

Replace the starter in `internal/tools/overview/testdata/success.json`. Preserve existing scenarios.
The second batch verifies the actual cross-service key mapping. The zero
count verifies that the output keeps a valid zero.

```json
{
  "name": "mapped projects with no open issues",
  "input": {
    "slug": "demo"
  },
  "batches": [
    [
      {
        "name": "repository",
        "args": {
          "slug": "demo"
        },
        "reply": {
          "name": "Demo",
          "sonarKey": "demo-main",
          "jiraKey": "DEM"
        }
      }
    ],
    [
      {
        "name": "quality",
        "args": {
          "key": "demo-main"
        },
        "reply": {
          "status": "OK"
        }
      },
      {
        "name": "issues",
        "args": {
          "project": "DEM"
        },
        "reply": {
          "total": 0
        }
      }
    ]
  ],
  "want": {
    "repository": "Demo",
    "qualityGate": "OK",
    "openIssues": 0
  }
}
```

Save this native test in `internal/tools/overview/handler_test.go`. It guards
against issuing a second batch with missing keys.

```go
package overview

import (
    "encoding/json"
    "testing"

    "github.com/bishoku/vmcp-tools/sdk"
)

func TestMissingMapping(t *testing.T) {
    calls := 0
    c := sdk.Context{Batch: func(req []sdk.Request) ([]json.RawMessage, error) {
        calls++
        if calls != 1 || len(req) != 1 || req[0].Name != "repository" {
            t.Fatalf("unexpected batch %d", calls)
        }
        return []json.RawMessage{json.RawMessage(`{"name":"Demo","jiraKey":"DEM","sonarKey":""}`)}, nil
    }}
    if _, err := Handle(c, Input{Slug: "demo"}); err == nil || calls != 1 {
        t.Fatalf("expected a mapping error after one batch, got %v after %d", err, calls)
    }
}
```

Also test upstream failures. Follow the [verification skill](../../vmcp-verify/SKILL.md)
and report the logical bindings the gateway operator needs.
