## What type of change?

- [ ] New feature
- [ ] Bug fix
- [ ] Refactor
- [ ] Docs update
- [ ] Tests only
- [ ] Infra or config (Docker, Compose, Terraform, CI)
- [ ] Other:

## Which parts does this change?

- [ ] User service
- [ ] Product service
- [ ] Order service
- [ ] Shared code (`models/`, `internal/`, root files)
- [ ] None of the above

## Description

**Problem:** <!-- What was wrong or missing? One or two sentences. -->

**Change:** <!-- What did you add, change or delete? Use simple words. -->

## Test results

<!-- Run the tests and paste the output, or add a screenshot. Required when you change a service or shared code. -->

```
$ go test ./...

```

## Checklist

- [ ] I wrote a handler test for each new endpoint behaviour before the code
- [ ] All tests pass
- [ ] I updated the docs when a documented decision changed

<!-- If an AI agent did the work, write the model and harness here. -->
