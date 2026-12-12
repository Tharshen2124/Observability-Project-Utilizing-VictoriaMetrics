# User service

## Get User
[x] Get a user by its id. The service returns 200.
[x] Get a user that does not exist. The service returns 404.

## Create User
[x] Create a user with a name and an email. The service returns 201.
[x] Reject a new user with no name or no email. The service returns 400.
[x] Reject a new user with an email that already exists. The service returns 409.

## Update User
[x] Update only the fields that the request contains. The service returns 200.
[x] Update a user that does not exist. The service returns 404.
[x] Reject an update with a body that is not valid JSON. The service returns 400.

## Delete User
[x] Delete a user. The service returns 204.
[x] Delete a user that does not exist. The service returns 404.

# Order service

## Get Order
[x] Get an order by its id. The service returns 200.
[x] Get an order that does not exist. The service returns 404.

## Create Order
[x] Create an order with a user id and a list of items. Each item has a product id and a quantity. The service sets the status to pending, copies the product price to each item and calculates the total. The service returns 201.
[x] Reject a new order with no user id, no items or a quantity less than 1. The service returns 400.
[x] Reject a new order with a product that does not exist. The service returns 400.
[x] Reject a new order with a quantity that is more than the product stock. The service returns 409.

## Confirm Order
[x] Confirm a pending order. The service removes the item quantities from the product stock and sets the status to completed. The service returns 200.
[x] Confirm an order that does not exist. The service returns 404.
[x] Reject a confirm for an order that is not pending. The service returns 409.
[x] Reject a confirm when a product does not have sufficient stock. The service returns 409.

## Delete Order
[x] Delete a pending order. The service returns 204.
[x] Delete an order that does not exist. The service returns 404.
[x] Reject a delete for an order that is not pending. The service returns 409.

# Product service

## Get Product
[x] Get a product by its id. The service returns 200.
[x] Get a product that does not exist. The service returns 404.

## Create Product
[x] Create a product with a name, a description, a price and a stock. The service returns 201.
[x] Reject a new product with no name, a negative price or a negative stock. The service returns 400.

## Update Product
[x] Update only the fields that the request contains. The service returns 200.
[x] Update a product that does not exist. The service returns 404.
[x] Reject an update with a body that is not valid JSON. The service returns 400.

## Delete Product
[x] Delete a product. The service returns 204.
[x] Delete a product that does not exist. The service returns 404.