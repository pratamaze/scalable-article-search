# Statistik dataset

| | 1 juta | 10 juta |
|---|---:|---:|
| Ukuran tabel | 1,5 GB | 14,5 GB |
| Waktu seed | 52 detik | 9 menit |
| Artikel milik author 1 | 30% | 30% |
| Jumlah author | 100 ribu | 100 ribu |

Seed 42, `--authors 100000`, PostgreSQL 17, tanpa `search_vec`, hanya primary key. Tahap 5 juta dilewati. Ukuran dibulatkan dari `pg_table_size` (1.532.076.032 dan 15.320.162.304 byte); GB pada tabel menggunakan basis 1.073.741.824 byte. Waktu adalah durasi load artikel pada log seeder, dibulatkan.

Dataset dibuat ulang pada 2026-12-15 (volume terhapus); created_at berbeda dari seed pertama, angka baseline sebelumnya tetap sebanding.
