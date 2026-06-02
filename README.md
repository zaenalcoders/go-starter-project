# Go Starter Project

Starter Project Go: Gin, GORM, MySQL, JWT, validation, middleware, cursor/pointer pagination, search, upload image, Redis queue, email template, dan migration SQL.

## Jalankan

```bash
cp .env.example .env
docker compose up --build -d
```

## Migration

```bash
# migrate semua file pending
docker compose exec api ./migrate up

# rollback batch terakhir
docker compose exec api ./migrate down

# drop via rollback semua lalu migrate ulang
docker compose exec api ./migrate fresh

# lihat status migration
docker compose exec api ./migrate status
```

Format file migration:

```sql
-- +migrate Up
CREATE TABLE example (...);

-- +migrate Down
DROP TABLE IF EXISTS example;
```

## Endpoint

```txt
POST   /api/auth/register
POST   /api/auth/login
GET    /api/profile

GET    /api/users?limit=10&pointer=0&search=admin
GET    /api/users/:id
POST   /api/users              admin
PUT    /api/users/:id          admin
DELETE /api/users/:id          admin

GET    /api/posts?limit=10&pointer=0&search=golang&status=published
GET    /api/posts/:id
POST   /api/posts              multipart/form-data, auth
PUT    /api/posts/:id          multipart/form-data, owner/admin
DELETE /api/posts/:id          owner/admin
```

## Create Post dengan upload image

```bash
curl -X POST http://localhost:8080/api/posts \
  -H "Authorization: Bearer TOKEN" \
  -F "title=Belajar Golang" \
  -F "content=Ini contoh content minimal sepuluh karakter" \
  -F "status=published" \
  -F "image=@/path/to/image.jpg"
```

File tersimpan ke:

```txt
storage/app/public/posts
```

Dan bisa diakses lewat:

```txt
http://localhost:8080/storage/posts/nama-file.jpg
```

## Pagination pointer

- `limit`: jumlah data, default 10, maksimum 100.
- `pointer`: cursor berbasis `id`. Halaman pertama pakai kosong atau `0`.
- Response mengembalikan `next_pointer`.

Contoh:

```bash
curl "http://localhost:8080/api/posts?limit=10&pointer=0&search=go"
```

