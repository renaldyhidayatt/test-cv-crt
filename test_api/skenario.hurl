GET http://localhost:8081/health
HTTP 200
[Asserts]
jsonpath "$.message" == "OK"


POST http://localhost:8081/api/products
Content-Type: application/json
{
  "name": "Keyboard Mechanical",
  "description": "Keyboard wireless",
  "price": 350000,
  "stock": 10
}
HTTP 201
[Captures]
produk_id: jsonpath "$.data.id"
[Asserts]
header "Content-Type" contains "application/json"
jsonpath "$.message" == "Product created successfully"
jsonpath "$.data.id" > 0
jsonpath "$.data.name" == "Keyboard Mechanical"
jsonpath "$.data.description" == "Keyboard wireless"
jsonpath "$.data.price" == 350000
jsonpath "$.data.stock" == 10
jsonpath "$.data.created_at" exists
jsonpath "$.data.updated_at" exists


POST http://localhost:8081/api/products
Content-Type: application/json
{
  "name": "Eskrim Wall's",
  "picture": "https://example.com/mouse.png",
  "description": "Mouse wireless 16000 DPI",
  "price": 250000,
  "stock": 5
}
HTTP 201
[Captures]
produk_kedua_id: jsonpath "$.data.id"
[Asserts]
jsonpath "$.message" == "Product created successfully"
jsonpath "$.data.picture" == "https://example.com/mouse.png"
jsonpath "$.data.price" == 250000


GET http://localhost:8081/api/products
HTTP 200
[Asserts]
jsonpath "$.message" == "Products retrieved successfully"
jsonpath "$.data" isCollection
jsonpath "$.meta.page" == 1
jsonpath "$.meta.limit" == 10
jsonpath "$.meta.total" >= 2
jsonpath "$.meta.total_pages" >= 1


GET http://localhost:8081/api/products/{{produk_id}}
HTTP 200
[Asserts]
jsonpath "$.message" == "Product retrieved successfully"
jsonpath "$.data.id" == {{produk_id}}
jsonpath "$.data.name" == "Keyboard Mechanical"
jsonpath "$.data.description" == "Keyboard wireless"
jsonpath "$.data.price" == 350000
jsonpath "$.data.stock" == 10


PUT http://localhost:8081/api/products/{{produk_id}}
Content-Type: application/json
{
  "name": "Keyboard Mechanical V2",
  "picture": "https://example.com/keyboard-v2.png",
  "description": "Keyboard wireless, switch hot-swap",
  "price": 425000,
  "stock": 8
}
HTTP 200
[Asserts]
jsonpath "$.message" == "Product updated successfully"
jsonpath "$.data.id" == {{produk_id}}
jsonpath "$.data.name" == "Keyboard Mechanical V2"
jsonpath "$.data.description" == "Keyboard wireless, switch hot-swap"
jsonpath "$.data.price" == 425000
jsonpath "$.data.stock" == 8
jsonpath "$.data.updated_at" exists


GET http://localhost:8081/api/products/{{produk_id}}
HTTP 200
[Asserts]
jsonpath "$.data.name" == "Keyboard Mechanical V2"
jsonpath "$.data.price" == 425000
jsonpath "$.data.stock" == 8


GET http://localhost:8081/api/products?page=1&limit=1
HTTP 200
[Asserts]
jsonpath "$.meta.page" == 1
jsonpath "$.meta.limit" == 1
jsonpath "$.data" count == 1
jsonpath "$.meta.total" >= 2
jsonpath "$.meta.total_pages" >= 2


GET http://localhost:8081/api/products?page=2&limit=1
HTTP 200
[Asserts]
jsonpath "$.meta.page" == 2
jsonpath "$.data" count == 1


GET http://localhost:8081/api/products?sort=price&order=asc
HTTP 200
[Asserts]
jsonpath "$.data[0].price" == 250000
jsonpath "$.data[1].price" == 425000

GET http://localhost:8081/api/products?sort=price&order=desc
HTTP 200
[Asserts]
jsonpath "$.data[0].price" == 425000
jsonpath "$.data[1].price" == 250000


POST http://localhost:8081/api/products
Content-Type: application/json
{
  "name": "",
  "description": "tanpa nama",
  "price": 10000,
  "stock": 1
}
HTTP 422
[Asserts]
jsonpath "$.errors.name" == "name is required"


POST http://localhost:8081/api/products
Content-Type: application/json
{
  "name": "Produk Harga Nol",
  "price": 0,
  "stock": 1
}
HTTP 422
[Asserts]
jsonpath "$.errors.price" == "price must be greater than 0"


POST http://localhost:8081/api/products
Content-Type: application/json
{
  "name": "Produk Stok Minus",
  "price": 15000,
  "stock": -3
}
HTTP 422
[Asserts]
jsonpath "$.errors.stock" == "stock must not be negative"


GET http://localhost:8081/api/products/999999999
HTTP 404
[Asserts]
jsonpath "$.message" contains "not found"


# Body JSON rusak (dikirim mentah dengan backtick multiline).
POST http://localhost:8081/api/products
Content-Type: application/json
```
{ "name": "rusak", }
```
HTTP 400
[Asserts]
jsonpath "$.message" contains "invalid request body"


POST http://localhost:8081/api/products
Content-Type: text/plain
```
name=Keyboard
```
HTTP 415
[Asserts]
jsonpath "$.message" contains "application/json"






