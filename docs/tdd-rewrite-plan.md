---
name: TDD-Rewrite-Plan
description: This document is for the developer and the agent. It gives the steps to rewrite the Go service from zero with test-driven development (TDD).
---

# Context

The old Go service has no tests. The developer does not remember how the code works. The developer wants to learn TDD thinking. Thus, the developer will write a new Go service from zero.

The new service replaces only the Go code. Do not change the compose file, the OTel collector configuration, the Victoria services, Grafana or Terraform.

# Rules for every step

1. Write a test before you write code.
2. Run the test and make sure that it fails. Read the failure message.
3. Write the smallest quantity of code that makes the test pass.
4. Make the code clean while all tests pass.
5. Commit after each passing test.

Keep each test small. If a test stays red for more than 10 minutes, delete it. Then write a smaller test.

# Step 0. Prepare the workspace

**Goal.** You have an empty Go module, and `go test ./...` runs with no errors.

1. Make a new branch with the name `tdd-rewrite`.
2. Make a new folder with the name `app/`.
3. Run `go mod init` in `app/`.
4. Keep the old service in the compose file until Step 6.

# Step 1. Write the test list

**Goal.** You have a list of behaviours. Each line in the list becomes one test.

1. Read the old handlers one time.
2. Write each behaviour as one short sentence. Use the list in the appendix as a start.
3. Close the old code. Do not copy code from the old service.
4. Add a new line to the list when a new idea comes to you. Do not write the test immediately.

# Step 2. Learn the TDD cycle with plain functions

**Goal.** You can do the red, green, refactor cycle without thinking about the steps.

1. Make a `domain` package. This package must not use HTTP or the database.
2. Start with the order total. Test one item first. Then test two items.
3. Add the stock check.
4. Add the validation rules for users, products, order items and order status.
5. Use table-driven tests when one function has many input cases.

# Step 3. Test the HTTP handlers with a fake store

**Goal.** All handler behaviours in the test list pass without Postgres.

1. Write each handler test with `httptest` before you write the handler.
2. Let the tests show which methods the handlers need from the store.
3. Write a `Store` interface in the handler package. Put only those methods in it.
4. Write a fake store that keeps data in memory.
5. Make a `Handler` struct that holds the store and the logger. Do not use package-level variables.
6. Make sure that each handler test checks the status code and the response body.

# Step 4. Add the Postgres store

**Goal.** The Postgres store passes the same tests as the fake store.

1. Write one set of store tests. Run the set against the fake store first.
2. Write the Postgres store. Run the same set of tests against Postgres in Docker.
3. Write a test for an order with two items where the second item has too little stock.
4. Make sure that this test shows no change to the stock of the first item.

# Step 5. Add logs, metrics and traces

**Goal.** The new service sends the same telemetry as the old service.

1. Write one helper function for error logs. Do not repeat the log fields in each handler.
2. Test the helper with a `slog` handler that writes to a `bytes.Buffer`.
3. Add the OpenTelemetry middleware.
4. Send requests to the new service. Find the logs, metrics and traces in Grafana.

# Step 6. Replace the old service

**Goal.** The new service runs in the compose file, and the old Go code is gone.

1. Change the compose file to build the service from `app/`.
2. Send one request to each endpoint with `curl`. Compare the results with the test list.
3. Delete the old Go folders.
4. Merge the `tdd-rewrite` branch into `main`.

# Step 7. Start the microservice restructure

**Goal.** You start `restructure_plan.md` with tests that protect each change.

Do not start this step before Step 6 is complete. Use the tests from Steps 2 to 4 to find errors when you split the service.

# Appendix. Test list from the old service

All endpoints that accept a body must return 400 when the JSON is not valid.

## Users

- Create a user with a name and an email. The service returns 201.
- Reject a new user with no name or no email. The service returns 400.
- Reject a new user with an email that already exists. The service returns 409.
- Get a user that does not exist. The service returns 404.

## Products

- List all products.
- Create a product. The service returns 201.
- Reject a new product with no name. The service returns 400.
- Reject a product with a negative price or a negative stock. The service returns 400.
- Get a product that does not exist. The service returns 404.
- Update only the fields that the request contains.
- Reject an update with an empty name, a negative price or a negative stock. The service returns 400.
- Update or delete a product that does not exist. The service returns 404.
- Delete a product. The service returns 204.

## Orders

- Reject an order with no `user_id` or no items. The service returns 400.
- Reject an item with no `product_id` or a quantity less than 1. The service returns 400.
- Reject an order for a user or a product that does not exist. The service returns 404.
- Reject an order when the stock is less than the quantity. The service returns 409.
- Calculate the total from the product price at the time of the order.
- Give each new order the status `pending`. The service returns 201.
- Decrease the stock for all items, or for no items.
- Get an order that does not exist. The service returns 404.
- List the orders of a user. Return 404 when the user does not exist.
- Accept only `pending`, `completed` or `cancelled` as a new status. Other values return 400.
- Update the status of an order that does not exist. The service returns 404.