# Dataset Statistics

Date: 2026-12-13

Seed parameters: `--rows 5000000 --authors 100000 --seed 42` (stage 5M).

```text
SELECT pg_size_pretty(pg_total_relation_size('articles'));
19 GB
```

```text
SELECT count(*) FROM articles;
5000000
```

```text
SELECT author_id, count(*) FROM articles GROUP BY 1 ORDER BY 2 DESC LIMIT 5;
1|1502002
55519|64
86334|64
20478|61
10643|61
```

The syndication author (ID 1) has 1,502,002 of 5,000,000 articles, or 30.04%, which is close to the expected 30% distribution. The articles table is about 19 GB, or about 3.8 KB per row without indexes; an estimated 50 million rows would require about 190 GB before indexes.
