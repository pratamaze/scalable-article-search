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
