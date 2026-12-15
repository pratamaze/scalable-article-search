# Fase 3.P1 — Audit repository

Tanggal audit: 2026-12-15

Audit read-only. Target yang ditetapkan: container
`scalable-article-search-postgres-1` (PostgreSQL 17), TCP 127.0.0.1:5432,
database `article`, kredensial dari `.env` (tidak disalin ke dokumen).

## Database: output asli lewat TCP

Perintah: `psql -X -h 127.0.0.1 -p 5432 -U "$DB_USER" -d article -v ON_ERROR_STOP=1`
dengan tiga argumen `-c` berikut:

```sql
SELECT inet_server_port(), current_database(), count(*) FROM articles;
\d articles
\di+ articles*
```

```text
 inet_server_port | current_database |  count  
------------------+------------------+---------
             5432 | article          | 5000000
(1 row)

                                                                                                    Table "public.articles"
   Column   |           Type           | Collation | Nullable |                                                                            Default                                                                             
------------+--------------------------+-----------+----------+----------------------------------------------------------------------------------------------------------------------------------------------------------------
 id         | bigint                   |           | not null | generated always as identity
 author_id  | bigint                   |           | not null | 
 title      | text                     |           | not null | 
 body       | text                     |           | not null | 
 created_at | timestamp with time zone |           | not null | now()
 updated_at | timestamp with time zone |           | not null | now()
 search_vec | tsvector                 |           |          | generated always as (setweight(to_tsvector('simple'::regconfig, title), 'A'::"char") || setweight(to_tsvector('simple'::regconfig, body), 'B'::"char")) stored
Indexes:
    "articles_pkey" PRIMARY KEY, btree (id)
Foreign-key constraints:
    "articles_author_id_fkey" FOREIGN KEY (author_id) REFERENCES authors(id)

                                               List of indexes
 Schema |     Name      | Type  |    Owner    |  Table   | Persistence | Access method |  Size  | Description 
--------+---------------+-------+-------------+----------+-------------+---------------+--------+-------------
 public | articles_pkey | index | usr_article | articles | permanent   | btree         | 107 MB | 
(1 row)

```

## Kapasitas disk: output asli `df -h`

```text
Filesystem      Size  Used Avail Use% Mounted on
tmpfs           764M  2.7M  761M   1% /run
/dev/nvme1n1p2  468G  339G  106G  77% /
tmpfs           3.8G  138M  3.6G   4% /dev/shm
tmpfs           5.0M  4.0K  5.0M   1% /run/lock
efivarfs        128K  109K   15K  89% /sys/firmware/efi/efivars
/dev/nvme1n1p1  511M  6.1M  505M   2% /boot/efi
tmpfs           764M  128K  764M   1% /run/user/1000
```

## Migration yang dipakai

Makefile `migrate-up` dan `migrate-down` memakai `-path db/migrations`.
Output asli `rg --files db/migrations | sort`:

```text
db/migrations/000001_create_table_authors.down.sql
db/migrations/000001_create_table_authors.up.sql
db/migrations/000002_create_table_articles.down.sql
db/migrations/000002_create_table_articles.up.sql
db/migrations/000003_align_articles_schema.down.sql
db/migrations/000003_align_articles_schema.up.sql
db/migrations/000004_add_search_vec_to_articles.down.sql
db/migrations/000004_add_search_vec_to_articles.up.sql
```

## Pencarian search_vec

Output asli `rg -n search_vec db internal cmd test go.mod`:

```text
db/migrations/000004_add_search_vec_to_articles.up.sql:1:ALTER TABLE articles ADD COLUMN search_vec tsvector
db/migrations/000004_add_search_vec_to_articles.down.sql:1:ALTER TABLE articles DROP COLUMN search_vec;
```

## Pencarian GORM pada go.mod dan kode Go

Output asli `rg -n gorm go.mod`:

```text
13:	gorm.io/driver/postgres v1.6.0
14:	gorm.io/gorm v1.31.1
```

Output asli `rg -n gorm --glob '*.go' .`:

```text
./test/helper_test.go:16:	"gorm.io/gorm"
./test/helper_test.go:19:func newIntegrationArticleUsecase(t *testing.T) (*usecase.ArticleUsecase, *gorm.DB, *repository.Transactor) {
./test/helper_test.go:55:func deleteArticle(t *testing.T, db *gorm.DB, id int64) {
./internal/repository/author_record.go:10:	ID        int64     `gorm:"primaryKey"`
./internal/repository/author_record.go:11:	Name      string    `gorm:"not null"`
./internal/repository/author_record.go:12:	CreatedAt time.Time `gorm:"not null"`
./internal/repository/article_repository.go:11:	"gorm.io/gorm"
./internal/repository/article_repository.go:16:	db *gorm.DB
./internal/repository/article_repository.go:20:func NewArticleRepository(db *gorm.DB) *ArticleRepository {
./internal/repository/article_repository.go:39:		if errors.Is(err, gorm.ErrRecordNotFound) {
./internal/repository/article_repository.go:52:		if errors.Is(err, gorm.ErrRecordNotFound) {
./internal/repository/author_repository.go:10:	"gorm.io/gorm"
./internal/repository/author_repository.go:15:	db *gorm.DB
./internal/repository/author_repository.go:19:func NewAuthorRepository(db *gorm.DB) *AuthorRepository {
./internal/repository/author_repository.go:27:		if errors.Is(err, gorm.ErrRecordNotFound) {
./internal/repository/article_record.go:10:	ID        int64     `gorm:"primaryKey"`
./internal/repository/article_record.go:11:	AuthorID  int64     `gorm:"not null"`
./internal/repository/article_record.go:12:	Title     string    `gorm:"size:200;not null"`
./internal/repository/article_record.go:13:	Content   string    `gorm:"column:body;not null"`
./internal/repository/article_record.go:14:	CreatedAt time.Time `gorm:"not null"`
./internal/repository/article_record.go:15:	UpdatedAt time.Time `gorm:"not null"`
./internal/repository/transactor.go:6:	"gorm.io/gorm"
./internal/repository/transactor.go:13:	db *gorm.DB
./internal/repository/transactor.go:17:func NewTransactor(db *gorm.DB) *Transactor {
./internal/repository/transactor.go:23:	if _, ok := ctx.Value(txKey{}).(*gorm.DB); ok {
./internal/repository/transactor.go:27:	return t.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
./internal/repository/transactor.go:33:func Conn(ctx context.Context, db *gorm.DB) *gorm.DB {
./internal/repository/transactor.go:34:	if tx, ok := ctx.Value(txKey{}).(*gorm.DB); ok {
./internal/config/database.go:7:	"gorm.io/driver/postgres"
./internal/config/database.go:8:	"gorm.io/gorm"
./internal/config/database.go:12:func OpenDatabase(ctx context.Context, config DatabaseConfig) (*gorm.DB, func() error, error) {
./internal/config/database.go:13:	db, err := gorm.Open(postgres.Open(config.URL), &gorm.Config{})
./internal/config/database.go:36:func NewReadinessCheck(db *gorm.DB) func(context.Context) error {
```

## Kesimpulan dan batas lingkup

- Query aktual memastikan port 5432, database article, dan 5.000.000 artikel.
- `search_vec` masih ada sebagai stored generated tsvector; 3.P2 dilakukan
  sebelum migration penghapusan pada 3.P3.
- Hasil aktual `\di+ articles*` hanya memuat `articles_pkey` (107 MB).
  Tidak ditemukan index sekunder artikel; primary key tidak boleh di-drop.
- GORM masih digunakan di config, repository, transactor, helper integration
  test, dan go.mod; penggantian hanya dilakukan pada 3.P4.
- Dataset 5 juta: **BUKAN angka final** sampai tahap 10 juta berhasil.
- Migration terakhir di repository adalah 000004; migration lama tidak diubah.
- CI menjalankan formatting, build, vet, unit test, migrate-up, integration
  test, golangci-lint, dan architecture lint. Audit ini hanya mengubah dokumen;
  build/vet/lint/test belum dijalankan pada 3.P1.

5433: PostgreSQL 18 host, tidak dipakai proyek (autentikasi kredensial aplikasi ditolak: FATAL: password authentication failed for user usr_article)

Keterangan port 5433 berasal dari instruksi tugas, bukan koneksi ulang.
Cluster PostgreSQL 14 dan 17 host berstatus down menurut instruksi tugas.
Tidak ada query ke port 5433. Tidak ada perubahan Fase 0–2.

## 3.P3 — Penghapusan search_vec dan pengosongan dataset

Tanggal: 2026-12-15. Seluruh query lewat TCP 127.0.0.1:5432/article.
Ukuran aktual sebelum migration, sesudah DROP COLUMN, dan sesudah TRUNCATE:

```text
      stage       | heap_bytes | total_bytes | total_size 
------------------+------------+-------------+------------
 before migration | 7624196096 | 20368605184 | 19 GB
(1 row)

5/u drop_search_vec (15.180582ms)
                                   Table "public.articles"
   Column   |           Type           | Collation | Nullable |           Default            
------------+--------------------------+-----------+----------+------------------------------
 id         | bigint                   |           | not null | generated always as identity
 author_id  | bigint                   |           | not null | 
 title      | text                     |           | not null | 
 body       | text                     |           | not null | 
 created_at | timestamp with time zone |           | not null | now()
 updated_at | timestamp with time zone |           | not null | now()
Indexes:
    "articles_pkey" PRIMARY KEY, btree (id)
Foreign-key constraints:
    "articles_author_id_fkey" FOREIGN KEY (author_id) REFERENCES authors(id)

       stage       | heap_bytes | total_bytes | total_size 
-------------------+------------+-------------+------------
 after drop column | 7624196096 | 20368605184 | 19 GB
(1 row)

TRUNCATE TABLE
     stage      | heap_bytes | total_bytes | total_size 
----------------+------------+-------------+------------
 after truncate |          0 |       16384 | 16 kB
(1 row)

 inet_server_port | current_database | articles | authors 
------------------+------------------+----------+---------
             5432 | article          |        0 |       0
(1 row)

```

Migration baru: `000005_drop_search_vec.up.sql` dan pasangan down yang disalin
persis dari `000004_add_search_vec_to_articles.up.sql`. Migration lama tidak
diubah. TRUNCATE dijalankan langsung pada database, tidak dimasukkan ke migration.
Pengurangan ukuran sesudah TRUNCATE berasal dari pengosongan seluruh dataset,
bukan pengukuran penghematan DROP COLUMN saja.

### Verifikasi 3.P3 — berhenti sebelum commit

- `go build ./...`: exit 0.
- `go vet ./...`: exit 0.
- `go test ./...`: exit 0 (usecase cached; package lain tanpa unit test).
- `make lint`: percobaan sandbox gagal memuat package (`no go files to analyze`).
  Pengulangan di luar sandbox exit 0: formatting, vet, golangci-lint
  (`0 issues.`), architecture lint (`OK - No warnings found`).
- `go test -count=1 -tags=integration -v ./test/...` pada TCP 5432/article:
  exit 1. Cuplikan output asli:

```text
=== RUN   TestArticleIntegrationCreateGetUpdate
    article_test.go:25: create article: not_found: author 1
--- FAIL: TestArticleIntegrationCreateGetUpdate (0.01s)
--- PASS: TestArticleIntegrationTransactionRollback (0.01s)
--- PASS: TestArticleIntegrationNestedTransactionRollback (0.01s)
FAIL
FAIL	github.com/pratamaze/scalable-search-engine/test	0.038s
FAIL
```

Penyebab: test mengasumsikan author id=1 dari migration 000001; TRUNCATE
menghapus author tersebut. Dua test rollback melaporkan PASS, tetapi log
menunjukkan INSERT gagal dengan foreign key SQLSTATE 23503 sebelum rollback
yang dimaksud diuji. Ini temuan test lama, tidak diperbaiki dalam 3.P3.
CI fresh migration membuat Example Author; kegagalan di atas terjadi pada
database lokal yang sudah di-TRUNCATE. Belum ada klaim hasil CI remote.

Sesuai aturan berhenti saat gagal, commit 3.P3 ditunda. Menunggu keputusan
untuk menyediakan fixture author sementara, mengulang integration test, lalu
mengosongkan kedua tabel kembali menggunakan TRUNCATE yang diizinkan.
Tidak ada perubahan kode Go atau konfigurasi CI.

### Verifikasi ulang 3.P3 — fixture disetujui pengguna

Tanggal: 2026-12-15. Pengguna mengizinkan satu INSERT sementara pada
5432/article, integration test ulang, kemudian TRUNCATE kembali. Query:

```sql
INSERT INTO authors (id, name) OVERRIDING SYSTEM VALUE
VALUES (1, 'Example Author') RETURNING id, name;
```

Output asli:

```text
 id |      name      
----+----------------
  1 | Example Author
(1 row)

INSERT 0 1
```

`go test -count=1 -tags=integration -v ./test/...`: exit 0, ketiga test lulus.
Cuplikan output asli (baris status test):

```text
=== RUN   TestArticleIntegrationCreateGetUpdate
--- PASS: TestArticleIntegrationCreateGetUpdate (0.01s)
=== RUN   TestArticleIntegrationTransactionRollback
--- PASS: TestArticleIntegrationTransactionRollback (0.01s)
=== RUN   TestArticleIntegrationNestedTransactionRollback
--- PASS: TestArticleIntegrationNestedTransactionRollback (0.01s)
PASS
ok  	github.com/pratamaze/scalable-search-engine/test	0.039s
```

Pada percobaan sebelumnya tanpa author 1, dua test rollback **lulus palsu
karena FK**: INSERT gagal dengan SQLSTATE 23503 sebelum pengujian rollback
yang dimaksud. Pada pengulangan dengan fixture, tidak ada error FK; pencarian
setelah rollback mencatat artikel id 4, 5, dan 6 tidak ditemukan. Kode test
tidak diubah; kelemahan assertion test lama dicatat sebagai temuan di luar
lingkup 3.P3.

Sesudah test, dijalankan:

```sql
TRUNCATE articles, authors RESTART IDENTITY;
SELECT inet_server_port(), current_database(),
       (SELECT count(*) FROM articles) AS articles,
       (SELECT count(*) FROM authors) AS authors;
```

Output asli:

```text
TRUNCATE TABLE
 inet_server_port | current_database | articles | authors 
------------------+------------------+----------+---------
             5432 | article          |        0 |       0
(1 row)

```

### Pemeriksaan penyediaan author 1 di CI

`.github/workflows/ci.yml` menyediakan service PostgreSQL 17-alpine dengan
database `app`, lalu menjalankan langkah `Migrate database` sebelum
`Integration tests`:

```sh
migrate -database "$DATABASE_URL" -path db/migrations up
go test -tags=integration ./test/...
```

Pada database CI baru, migration `000001_create_table_authors.up.sql`
membuat kolom `id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY`, kemudian:

```sql
INSERT INTO authors (name) VALUES ('Example Author');
```

INSERT pertama mendapatkan id 1. Migration berikutnya sampai 000005 tidak
menghapus author itu; TRUNCATE lokal bukan bagian migration atau workflow.
Jadi CI menyediakan author 1 melalui migration 000001, tanpa langkah fixture
terpisah. Ini hasil inspeksi workflow/migration, bukan klaim menjalankan CI
remote. Workflow, kode test, dan migration 000001–000004 tidak diubah.

Build/vet/unit test/lint yang sudah lulus pada verifikasi sebelumnya tetap
berlaku: tidak ada perubahan kode Go sejak pemeriksaan tersebut. Integration
test ulang lulus dalam 0,039 detik. Kondisi akhir database: articles=0,
authors=0, setelah TRUNCATE RESTART IDENTITY. Hambatan verifikasi 3.P3 selesai.
