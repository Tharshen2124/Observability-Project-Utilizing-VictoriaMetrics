# Project Overview
- A set of Go microservices that send telemetry to the Grafana LGTM stack (Loki, Grafana, Tempo, Mimir). 
- Logs are also saved to a GCP bucket. 
- There will be 3 microservices which consist of a user microservice, an order microservice and a product microservice

## Taste 
- Prioritise utilising the Go standard library for implementing functionalities. 
- Implementations/Code that are difficult to implement with the standard library, should consider using alternatives such as 3rd party packages.
- Follow test-driven development for endpoints: write a handler test for each behaviour before you write the code.
- For code that is not an endpoint handler, write a test only when the code has complex logic: a calculation, parsing, or a branch that changes the result. Example: no test for `requireEnv`; a test for the order total calculation.
- If a rule here fights the task in front of you, say so loudly and get a human sign-off before breaking it.

# Documentation
- Most code changes do not need an internal documentation change. Agents can read the code.
- Write architecture and high-level docs (not code implementation) in ASD-STE100 using the asd-ste100 skill
	- Strict mode for procedures, runbooks, setup steps, error messages and tool descriptions
	- STE-flavored mode for READMEs, architecture overviews, design docs and PR descriptions
	- In mixed docs, use strict mode for any procedure section
- When a documented decision changes, rewrite or remove the affected text

# Pull Requests
- Never open a PR unless the developer explicitly asks for one.
- Branch Title: conventional branch name, plain language, e.g `fix/user-create-endpoint`
- Title: conventional commit, plain language, e.g. `fix: user create endpoint is now idempotent`.
- Body: the problem in a sentence or two, then how you fixed it. End with the model and harness that did the work.
- One request is one PR. Split it only when the maintainer asks.

