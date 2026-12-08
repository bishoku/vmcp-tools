# Sequential

Call repository first. Stop on error and validate the key before issuing the second call.
```go
repo, err := repository.Call(c, repository.Input{Slug: in.Slug})
if err != nil { return Output{}, err }
if repo.SonarKey == "" { return Output{}, errors.New("missing Sonar key") }
gate, err := quality.Call(c, quality.Input{Key: repo.SonarKey})
if err != nil { return Output{}, err }
```
Use gate.Status in the response. Record two ordered batches in the fixture.
