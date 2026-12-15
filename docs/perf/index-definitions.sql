-- 3.P5, 2026-12-15. TCP 127.0.0.1:5432/article.
-- Query definisi index sekunder pada public.articles dan public.authors:
-- SELECT p.schemaname, p.tablename, p.indexname, p.indexdef
-- FROM pg_indexes p JOIN pg_class c ON c.relname = p.indexname
-- JOIN pg_namespace n ON n.oid = c.relnamespace AND n.nspname = p.schemaname
-- JOIN pg_index i ON i.indexrelid = c.oid
-- WHERE p.schemaname = 'public' AND p.tablename IN ('articles', 'authors')
-- AND NOT i.indisprimary ORDER BY p.tablename, p.indexname;
-- Output asli (dibungkus komentar SQL):
/*
 schemaname | tablename | indexname | indexdef 
------------+-----------+-----------+----------
(0 rows)

                                                 List of indexes
 Schema |     Name      | Type  |    Owner    |  Table   | Persistence | Access method |    Size    | Description 
--------+---------------+-------+-------------+----------+-------------+---------------+------------+-------------
 public | articles_pkey | index | usr_article | articles | permanent   | btree         | 8192 bytes | 
(1 row)

                                                List of indexes
 Schema |     Name     | Type  |    Owner    |  Table  | Persistence | Access method |    Size    | Description 
--------+--------------+-------+-------------+---------+-------------+---------------+------------+-------------
 public | authors_pkey | index | usr_article | authors | permanent   | btree         | 8192 bytes | 
(1 row)

*/
-- tidak ada index sekunder, hanya primary key
-- Tidak ada DROP INDEX yang dijalankan. Primary key kedua tabel dipertahankan.
