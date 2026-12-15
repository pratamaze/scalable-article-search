# 3.P2 — Penyimpanan search_vec

Tanggal: 2026-12-15. Target TCP 127.0.0.1:5432, database article.
Dataset 5.000.000 artikel: **BUKAN angka final** untuk baseline Fase 3.
Pengukuran dilakukan sebelum penghapusan kolom, dalam transaksi read-only.

## Query yang dijalankan

```sql
BEGIN READ ONLY;
SET LOCAL statement_timeout = '10min';
SELECT pg_total_relation_size('articles') AS total_bytes,
       pg_size_pretty(pg_total_relation_size('articles')) AS total_size;
WITH sample AS MATERIALIZED (
  SELECT id, author_id, title, body, created_at, updated_at, search_vec
  FROM articles LIMIT 200000
)
SELECT count(*) AS sample_rows,
 round(avg(pg_column_size(search_vec)), 2) AS avg_search_vec_bytes,
 sum(pg_column_size(ROW(id, author_id, title, body, created_at, updated_at))) AS without_vec_bytes,
 pg_size_pretty(sum(pg_column_size(ROW(id, author_id, title, body, created_at, updated_at)))) AS without_vec_size,
 sum(pg_column_size(ROW(id, author_id, title, body, created_at, updated_at, search_vec))) AS with_vec_bytes,
 pg_size_pretty(sum(pg_column_size(ROW(id, author_id, title, body, created_at, updated_at, search_vec)))) AS with_vec_size
FROM sample;
COMMIT;
```

## Output asli

```text
BEGIN
SET
 total_bytes | total_size 
-------------+------------
 20368605184 | 19 GB
(1 row)

 sample_rows | avg_search_vec_bytes | without_vec_bytes | without_vec_size | with_vec_bytes | with_vec_size 
-------------+----------------------+-------------------+------------------+----------------+---------------
      200000 |              2265.42 |         278874368 | 266 MB           |      778254042 | 742 MB
(1 row)

COMMIT
```

## Interpretasi

Ukuran total relation aktual adalah 20.368.605.184 byte (19 GB menurut
PostgreSQL), termasuk index dan TOAST. Rata-rata `pg_column_size(search_vec)`
pada sampel adalah 2.265,42 byte.

Perbandingan record pada 200.000 baris menghasilkan 278.874.368 byte tanpa
search_vec versus 778.254.042 byte dengan search_vec: selisih 499.379.674 byte
(sekitar 64,17% dari ukuran record dengan kolom). Ini ukuran representasi record
yang dihitung query, bukan dua tabel fisik hasil salinan. Tidak ada tabel baru
yang dibuat. Angka ini tidak mencakup page overhead, index, atau tata letak
TOAST tabel fisik; tidak boleh disamakan dengan penghematan disk aktual sesudah
DROP COLUMN. Rata-rata ukuran kolom tersimpan dan selisih ukuran record dapat
berbeda karena representasi/compression serta alignment.

Sampel menggunakan LIMIT tanpa pengacakan, sehingga hasilnya merupakan
estimasi dan tidak dijamin mewakili seluruh dataset. Angka di atas diukur ulang,
bukan angka dari rencana (295 MB/801 MB).

Alasan membuang kolom: mengurangi penyimpanan representasi search vector yang
kontribusinya terukur pada sampel, serta menghindari duplikasi dengan pencarian
kata melalui OpenSearch pada tahap berikutnya. Tidak ada klaim peningkatan
kecepatan. DROP COLUMN sendiri tidak menjamin ruang disk langsung berkurang;
ukuran sebelum/sesudah TRUNCATE dicatat terpisah pada 3.P3.
