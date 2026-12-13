ALTER TABLE articles
    ALTER COLUMN title TYPE VARCHAR(200);

ALTER TABLE articles
    RENAME COLUMN body TO content;

CREATE INDEX articles_author_id_idx ON articles (author_id);
