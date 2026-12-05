# authentication

## Iterasi 1

Goalnya, service lain perlu ngecek ini request punya user mana.
Maka ditambah auth middleware untuk ngecek access token dari user, lalu inject userid (dan role jika perlu)

Untuk pertama, kita cuma butuh access token.
belum perlu client membuat user.

untuk client dapat access token, cukup get ke /auth/login (tanpa perlu body), dan yang direturn adalah default user

### JWT

signing algorithm: RS256

claims

```json
{
  "sub": "550e8400-e29b-41d4-a716-446655440000", // user_id
  "role": "user",
  "iss": "hayugawe-auth",
  "iat": 1733377680,
  "exp": 1733464080
}
```

### objects

- user (entity)
  - id
- access_token (gak tau apaan)
  - claims (minta ai tentukan)

### openapi spec

GET /auth/login (public)
response body: { access_token: string}

### Diluar scope

- session
- refresh token
- user yang ribet (user hanya id saja dulu)

### auth middleware

di middleware, cek authorization untuk dapatkan access token format bearer.
verify token
jika verified, buat object user (id dan role) lalu inject ke context (go way)

### handler

di handler, ambil context, input ke commands atau query (butuh user (id dan role))

### application

commands atau queries gak peduli dari mana asalnya object user, yang penting ada.

### Impacted

#### Task Service

Sekarang http server task service membutuhkan Authorization field di request header dengan format Bearer.
yang harus dirubah:

- openapi spec
- middleware
- http handler
- application layer
- repository
- domain

entity: user

- id string

#### Frontend

Sekarang untuk request ke task server membutuhkan access token
access token diminta ke /auth/login (body kosong untuk sementara)
http api shapenya berdasar auth openapi spec

### tasks

- [x] update auth openapi spec
- [ ] tambah securityschme task openapi spec
