# Parallel

After resolving both keys, use distinct reply destinations.
```go
var gate quality.Output
var counts issues.Output
err := c.Parallel(quality.Request(quality.Input{Key: repo.SonarKey}, &gate),
    issues.Request(issues.Input{Project: repo.JiraKey}, &counts))
if err != nil { return Output{}, err }
```
Keep these calls in one fixture batch. See the [complete tested handler](../../vmcp-compose/references/repository-overview.md).
