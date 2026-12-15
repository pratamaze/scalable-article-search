\timing on
SET statement_timeout = '10min';

-- S1 environment: terkecil dari 575 kata pada sampel 200000 baris pertama
-- ORDER BY id LIMIT 200000; 46742 baris (23,371%), bukan klaim seluruh dataset.
-- query: s1_environment
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, title, created_at FROM articles
WHERE (title ILIKE '%environment%' OR body ILIKE '%environment%')
ORDER BY created_at DESC, id DESC LIMIT 20;

-- query: s2_yang
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, title, created_at FROM articles
WHERE (title ILIKE '%yang%' OR body ILIKE '%yang%')
ORDER BY created_at DESC, id DESC LIMIT 20;

-- query: s3_ekonomi_growth
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, title, created_at FROM articles
WHERE (title ILIKE '%ekonomi%' OR body ILIKE '%ekonomi%')
  AND (title ILIKE '%growth%' OR body ILIKE '%growth%')
ORDER BY created_at DESC, id DESC LIMIT 20;

-- query: s4_yang_author
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, title, created_at FROM articles
WHERE (title ILIKE '%yang%' OR body ILIKE '%yang%') AND author_id = 1
ORDER BY created_at DESC, id DESC LIMIT 20;

-- counts: dijalankan satu kali untuk semua kondisi.
SELECT count(*) FILTER (WHERE title ILIKE '%environment%' OR body ILIKE '%environment%') AS s1,
       count(*) FILTER (WHERE title ILIKE '%yang%' OR body ILIKE '%yang%') AS s2,
       count(*) FILTER (WHERE (title ILIKE '%ekonomi%' OR body ILIKE '%ekonomi%') AND (title ILIKE '%growth%' OR body ILIKE '%growth%')) AS s3,
       count(*) FILTER (WHERE (title ILIKE '%yang%' OR body ILIKE '%yang%') AND author_id = 1) AS s4
FROM articles;
