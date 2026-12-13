DROP INDEX articles_author_id_idx;

ALTER TABLE articles
    RENAME COLUMN content TO body;

ALTER TABLE articles
    ALTER COLUMN title TYPE TEXT;
