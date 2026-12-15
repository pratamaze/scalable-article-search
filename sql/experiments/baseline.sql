\timing on
SET statement_timeout = '10min';

-- query: listing_first
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, title, created_at FROM articles ORDER BY created_at DESC, id DESC LIMIT 20;

-- Ambil cursor artikel id 5000000 untuk halaman lanjutan.
SELECT created_at AS cursor_created_at, id AS cursor_id FROM articles WHERE id = 5000000 \gset

-- query: listing_next
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, title, created_at FROM articles
WHERE (created_at, id) < (:'cursor_created_at'::timestamptz, :cursor_id)
ORDER BY created_at DESC, id DESC LIMIT 20;

-- query: listing_offset_10000
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, title, created_at FROM articles ORDER BY created_at DESC, id DESC LIMIT 20 OFFSET 10000;

-- query: listing_offset_1000000
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, title, created_at FROM articles ORDER BY created_at DESC, id DESC LIMIT 20 OFFSET 1000000;

-- query: author_small
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, title, created_at FROM articles
WHERE author_id IN (SELECT id FROM authors WHERE lower(name)=lower('wawan permana'))
ORDER BY created_at DESC, id DESC LIMIT 20;

-- query: author_syndication
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, title, created_at FROM articles
WHERE author_id IN (SELECT id FROM authors WHERE lower(name)=lower('Syndication Wire'))
ORDER BY created_at DESC, id DESC LIMIT 20;

-- query: author_duplicate_name
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, title, created_at FROM articles
WHERE author_id IN (SELECT id FROM authors WHERE lower(name)=lower('john haryanto'))
ORDER BY created_at DESC, id DESC LIMIT 20;
