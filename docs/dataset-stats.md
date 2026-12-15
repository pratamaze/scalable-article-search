# Dataset statistics — Fase 3.P6

Tanggal: 2026-12-15. Target: TCP 127.0.0.1:5432/article, PostgreSQL 17.
Migration 000005 aktif: tanpa search_vec. Seeder tidak diubah.
Parameter tetap: `--authors 100000 --seed 42`; tahap 5 juta dilewati sesuai
instruksi pengguna. Setiap tahap diawali TRUNCATE articles, authors RESTART
IDENTITY, dan diakhiri VACUUM (ANALYZE) articles.

| Pengukuran | 1 juta | 10 juta |
|---|---:|---:|
| Artikel aktual | 1.000.000 | 10.000.000 |
| Author yang dihasilkan | 100.000 | 100.000 |
| Nama author berbeda | 19.865 | 19.865 |
| Load artikel (log seeder, detik) | 52,047095833 | 537,095177741 |
| ANALYZE bawaan seeder (detik) | 0,388206362 | 2,48089313 |
| VACUUM ANALYZE tambahan (detik) | 1,512824 | 28,497245 |
| Heap articles (byte) | 1.336.410.112 | 13.371.441.152 |
| Tabel termasuk TOAST/FSM/VM (byte) | 1.532.076.032 | 15.320.162.304 |
| articles_pkey (byte) | 22.487.040 | 224.632.832 |
| Total relation articles (byte) | 1.554.563.072 | 15.544.795.136 |
| Artikel author 1 | 300.427 (30,0427%) | 3.001.217 (30,01217%) |
| Disk sebelum seed | 125 GB bebas, 72% terpakai | 123 GB bebas, 73% terpakai |
| Disk sesudah pengukuran | 123 GB bebas, 73% terpakai | 110 GB bebas, 76% terpakai |

Load artikel memakai duration dari log seeder (termasuk generasi dan COPY,
tidak termasuk insert author dan ANALYZE). Durasi wrapper tahap 1 juta adalah
60 detik, termasuk interval pemantauan sampai 10 detik; bukan waktu load murni.
Ukuran tabel berasal dari pg_table_size, heap dari pg_relation_size, dan total
dari pg_total_relation_size. Angka sebelum penghapusan search_vec tidak dipakai
untuk memperkirakan ukuran dataset ini.

## Verifikasi wajib tahap 1 juta

Output asli `SELECT author_id, count(*) FROM articles GROUP BY 1 ORDER BY 2 DESC LIMIT 3;`:

```text
 author_id | count
-----------+--------
         1 | 300427
     30605 |     22
     18741 |     20
(3 rows)
```

Output `SELECT id, name FROM authors WHERE id = 1;`:

```text
 id |       name
----+------------------
  1 | Syndication Wire
(1 row)
```

Hasil memenuhi syarat untuk TRUNCATE dan seed langsung 10 juta dengan seed
42 yang sama. Seeder memakai waktu saat proses berjalan untuk rentang tanggal
250 hari; seed yang sama tidak membuat timestamp kedua tahap identik.

Log progres dan df tersedia sementara di `/tmp/article-prepare-seed-1m.log`
dan `/tmp/article-prepare-seed-10m.log`. Disk diperiksa tiap 10 detik selama
load; proses dihentikan bila ruang bebas kurang dari 20 GiB atau penggunaan
lebih dari 90%. Tahap 10 juta selesai dan menjadi dataset final untuk baseline Prepare.
Durasi wrapper 10 juta adalah 541 detik, termasuk interval pemantauan.
Disk sesudah TRUNCATE sebelum load 10 juta: 125 GB bebas, 73% terpakai.
Angka disk GB mengikuti tampilan df -h (pembulatan).

## Output asli pengukuran tahap 10 juta

```text
seed_wall_seconds=541 (includes monitoring interval up to 10 seconds)
Timing is on.
VACUUM
Time: 28497.245 ms (00:28.497)
 inet_server_port | current_database | articles 
------------------+------------------+----------
             5432 | article          | 10000000
(1 row)

Time: 1482.340 ms (00:01.482)
 heap_bytes  | table_bytes | pkey_bytes | total_bytes 
-------------+-------------+------------+-------------
 13371441152 | 15320162304 |  224632832 | 15544795136
(1 row)

Time: 2.057 ms
 author_id |  count  
-----------+---------
         1 | 3001217
     44467 |     107
     47441 |     107
(3 rows)

Time: 22711.211 ms (00:22.711)
 id |       name       
----+------------------
  1 | Syndication Wire
(1 row)

Time: 6.392 ms
Filesystem      Size  Used Avail Use% Mounted on
/dev/nvme1n1p2  468G  335G  110G  76% /
```
