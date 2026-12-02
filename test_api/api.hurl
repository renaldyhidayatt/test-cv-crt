GET http://localhost:8081/health
HTTP 200
[Asserts]
header "Content-Type" contains "application/json"
jsonpath "$.message" == "OK"
jsonpath "$.data.env" exists


POST http://localhost:8081/api/products
Content-Type: application/json
{
  "name": "Keyboard Mechanical HURL",
  "picture": "https://example.com/keyboard.png",
  "description": "Keyboard wireless untuk smoke test",
  "price": 350000,
  "stock": 10
}
HTTP 201
[Captures]
product_id: jsonpath "$.data.id"
[Asserts]
header "Content-Type" contains "application/json"
jsonpath "$.message" == "Product created successfully"
jsonpath "$.data.id" > 0
jsonpath "$.data.name" == "Keyboard Mechanical HURL"
jsonpath "$.data.picture" == "https://example.com/keyboard.png"
jsonpath "$.data.description" == "Keyboard wireless untuk smoke test"
jsonpath "$.data.price" == 350000
jsonpath "$.data.stock" == 10
jsonpath "$.data.created_at" exists
jsonpath "$.data.updated_at" exists

GET http://localhost:8081/api/products
HTTP 200
[Asserts]
jsonpath "$.message" == "Products retrieved successfully"
jsonpath "$.data" isCollection
jsonpath "$.meta.page" == 1
jsonpath "$.meta.limit" == 10
jsonpath "$.meta.total" >= 1
jsonpath "$.meta.total_pages" >= 1


GET http://localhost:8081/api/products/{{product_id}}
HTTP 200
[Asserts]
jsonpath "$.message" == "Product retrieved successfully"
jsonpath "$.data.id" == {{product_id}}
jsonpath "$.data.name" == "Keyboard Mechanical HURL"
jsonpath "$.data.price" == 350000


PUT http://localhost:8081/api/products/{{product_id}}
Content-Type: application/json
{
  "name": "Keyboard Mechanical HURL V2",
  "picture": "",
  "description": "diubah oleh hurl",
  "price": 400000,
  "stock": 3
}
HTTP 200
[Asserts]
jsonpath "$.message" == "Product updated successfully"
jsonpath "$.data.id" == {{product_id}}
jsonpath "$.data.name" == "Keyboard Mechanical HURL V2"
jsonpath "$.data.description" == "diubah oleh hurl"
jsonpath "$.data.price" == 400000
jsonpath "$.data.stock" == 3
jsonpath "$.data.created_at" exists
jsonpath "$.data.updated_at" exists


GET http://localhost:8081/api/products?search=hurl
HTTP 200
[Asserts]
jsonpath "$.meta.total" >= 1
jsonpath "$.data[0].name" contains "HURL"


GET http://localhost:8081/api/products?page=1&limit=2&sort=price&order=desc
HTTP 200
[Asserts]
jsonpath "$.meta.page" == 1
jsonpath "$.meta.limit" == 2
jsonpath "$.data" count <= 2
jsonpath "$.data[0].price" exists


GET http://localhost:8081/api/products?sort=name&order=asc&limit=3
HTTP 200
[Asserts]
jsonpath "$.data" isCollection
jsonpath "$.data[0].name" exists


GET http://localhost:8081/api/products?sort=harga
HTTP 422
[Asserts]
jsonpath "$.message" contains "sort"
jsonpath "$.errors.sort" exists


POST http://localhost:8081/api/products
Content-Type: application/json
{
  "name": "   ",
  "price": 0,
  "stock": -1
}
HTTP 422
[Asserts]
jsonpath "$.message" == "Validation failed"
jsonpath "$.errors.name" == "name is required"
jsonpath "$.errors.price" == "price must be greater than 0"
jsonpath "$.errors.stock" == "stock must not be negative"


POST http://localhost:8081/api/products
Content-Type: application/json
{
  "name": "Produk Gambar Salah",
  "picture": "bukan-url",
  "price": 1000,
  "stock": 1
}
HTTP 422
[Asserts]
jsonpath "$.errors.picture" exists


# Body dikirim mentah (backtick multiline) supaya JSON-nya benar-benar tidak valid.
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


GET http://localhost:8081/api/products/abc
HTTP 400
[Asserts]
jsonpath "$.message" contains "positive integer"


GET http://localhost:8081/api/products/999999999
HTTP 404
[Asserts]
jsonpath "$.message" contains "not found"


GET http://localhost:8081/api/tidak-ada
HTTP 404
[Asserts]
jsonpath "$.message" == "Not Found"


PATCH http://localhost:8081/api/products
HTTP 405
[Asserts]
jsonpath "$.message" == "Method Not Allowed"


DELETE http://localhost:8081/api/products/{{product_id}}
HTTP 200
[Asserts]
jsonpath "$.message" == "Product deleted successfully"


GET http://localhost:8081/api/products/{{product_id}}
HTTP 404
[Asserts]
jsonpath "$.message" contains "not found"
