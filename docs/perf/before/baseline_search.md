# Baseline search sebelum index

Dataset 10.000.000 artikel, seed 42, PostgreSQL 17, hanya primary key pada
articles, tanpa search_vec. Query: `sql/experiments/baseline_search.sql`.
`statement_timeout` 10 menit. Count dihitung sekali untuk semua kondisi.

S1 `environment` adalah nilai terkecil dari 575 kata unik wordlist pada sampel
200.000 artikel pertama berdasarkan `ORDER BY id LIMIT 200000`; 46.742 artikel
(23,371%) cocok. Pemilihan menggunakan pemindai substring Go sementara yang
membaca sampel lewat pgx, dan jumlah kandidat diverifikasi menggunakan ILIKE
PostgreSQL. Ini pemilihan dari sampel, bukan klaim kata paling jarang pada
seluruh dataset. Bahkan nilai terkecil cocok pada porsi besar sampel: data
buatan ini tidak menunjukkan kata yang langka pada sampel tersebut.

| Kondisi | Jenis scan | Execution Time cold (ms) | Execution Time warm (ms) | Jumlah hasil |
|---|---|---:|---:|---:|
| S1 environment | Parallel Seq Scan | 83802.584 | 90948.102 | 2364675 |
| S2 yang | Parallel Seq Scan | 82297.187 | 84705.105 | 2363803 |
| S3 ekonomi AND growth | Parallel Seq Scan | 110316.815 | 113906.016 | 182810 |
| S4 yang AND author_id=1 | Parallel Seq Scan | 29496.348 | 29718.214 | 709738 |

Semua plan membaca seluruh tabel articles melalui parallel sequential scan.
ILIKE mencari substring tanpa stemming. S3 memiliki waktu eksekusi tertinggi
pada kedua pass, sedangkan S4 terendah; ini adalah hasil pengukuran pada
konfigurasi dan dataset ini.

Cold pass dimulai setelah satu restart container, yang mengosongkan shared
buffers PostgreSQL, tetapi cache OS tidak dikosongkan. Keempat cold query
berjalan berurutan sehingga hanya query pertama dimulai dengan shared buffers
kosong; query berikutnya dapat memakai halaman yang dibaca sebelumnya. Warm
pass berikutnya juga berjalan berurutan. `shared_buffers` 128 MB. Suatu
percobaan awal S1 cold (81.690,096 ms) dibuang karena runner semula menyusun
warm sebelum seluruh cold; pengukuran pada tabel berasal dari restart ulang
dan urutan yang diperbaiki. Tidak ada klaim cold disk fisik.

## Output count asli

```text
SET
   s1    |   s2    |   s3   |   s4   
---------+---------+--------+--------
 2364675 | 2363803 | 182810 | 709738
(1 row)

```

## s1_environment — cold

```text
SET
                                                                    QUERY PLAN                                                                     
---------------------------------------------------------------------------------------------------------------------------------------------------
 Limit  (cost=1707977.10..1707979.44 rows=20 width=65) (actual time=83776.049..83786.339 rows=20 loops=1)
   Buffers: shared hit=2559458 read=1869990
   ->  Gather Merge  (cost=1707977.10..1813873.96 rows=907624 width=65) (actual time=83715.601..83725.888 rows=20 loops=1)
         Workers Planned: 2
         Workers Launched: 2
         Buffers: shared hit=2559458 read=1869990
         ->  Sort  (cost=1706977.08..1708111.61 rows=453812 width=65) (actual time=83699.989..83699.992 rows=16 loops=3)
               Sort Key: created_at DESC, id DESC
               Sort Method: top-N heapsort  Memory: 28kB
               Buffers: shared hit=2559458 read=1869990
               Worker 0:  Sort Method: top-N heapsort  Memory: 28kB
               Worker 1:  Sort Method: top-N heapsort  Memory: 28kB
               ->  Parallel Seq Scan on articles  (cost=0.00..1694901.31 rows=453812 width=65) (actual time=43.617..83480.012 rows=788225 loops=3)
                     Filter: ((title ~~* '%environment%'::text) OR (body ~~* '%environment%'::text))
                     Rows Removed by Filter: 2545108
                     Buffers: shared hit=2559370 read=1869990
 Planning:
   Buffers: shared hit=91 read=27
 Planning Time: 5.878 ms
 JIT:
   Functions: 13
   Options: Inlining true, Optimization true, Expressions true, Deforming true
   Timing: Generation 1.255 ms (Deform 0.457 ms), Inlining 116.751 ms, Optimization 33.546 ms, Emission 36.042 ms, Total 187.594 ms
 Execution Time: 83802.584 ms
(24 rows)

```

## s1_environment — warm

```text
SET
                                                                    QUERY PLAN                                                                     
---------------------------------------------------------------------------------------------------------------------------------------------------
 Limit  (cost=1707977.10..1707979.44 rows=20 width=65) (actual time=90920.602..90931.035 rows=20 loops=1)
   Buffers: shared hit=2559477 read=1869971
   ->  Gather Merge  (cost=1707977.10..1813873.96 rows=907624 width=65) (actual time=90858.348..90868.779 rows=20 loops=1)
         Workers Planned: 2
         Workers Launched: 2
         Buffers: shared hit=2559477 read=1869971
         ->  Sort  (cost=1706977.08..1708111.61 rows=453812 width=65) (actual time=90840.957..90840.959 rows=16 loops=3)
               Sort Key: created_at DESC, id DESC
               Sort Method: top-N heapsort  Memory: 28kB
               Buffers: shared hit=2559477 read=1869971
               Worker 0:  Sort Method: top-N heapsort  Memory: 28kB
               Worker 1:  Sort Method: top-N heapsort  Memory: 28kB
               ->  Parallel Seq Scan on articles  (cost=0.00..1694901.31 rows=453812 width=65) (actual time=55.841..90599.572 rows=788225 loops=3)
                     Filter: ((title ~~* '%environment%'::text) OR (body ~~* '%environment%'::text))
                     Rows Removed by Filter: 2545108
                     Buffers: shared hit=2559389 read=1869971
 Planning:
   Buffers: shared hit=87 read=31
 Planning Time: 5.846 ms
 JIT:
   Functions: 13
   Options: Inlining true, Optimization true, Expressions true, Deforming true
   Timing: Generation 1.158 ms (Deform 0.470 ms), Inlining 148.205 ms, Optimization 38.014 ms, Emission 38.677 ms, Total 226.053 ms
 Execution Time: 90948.102 ms
(24 rows)

```

## s2_yang — cold

```text
SET
                                                                    QUERY PLAN                                                                     
---------------------------------------------------------------------------------------------------------------------------------------------------
 Limit  (cost=1708259.11..1708261.45 rows=20 width=65) (actual time=82266.585..82278.131 rows=20 loops=1)
   Buffers: shared hit=2560834 read=1869965
   ->  Gather Merge  (cost=1708259.11..1816629.01 rows=928820 width=65) (actual time=82196.982..82208.526 rows=20 loops=1)
         Workers Planned: 2
         Workers Launched: 2
         Buffers: shared hit=2560834 read=1869965
         ->  Sort  (cost=1707259.09..1708420.11 rows=464410 width=65) (actual time=82179.204..82179.206 rows=16 loops=3)
               Sort Key: created_at DESC, id DESC
               Sort Method: top-N heapsort  Memory: 28kB
               Buffers: shared hit=2560834 read=1869965
               Worker 0:  Sort Method: top-N heapsort  Memory: 29kB
               Worker 1:  Sort Method: top-N heapsort  Memory: 29kB
               ->  Parallel Seq Scan on articles  (cost=0.00..1694901.31 rows=464410 width=65) (actual time=47.970..81945.500 rows=787934 loops=3)
                     Filter: ((title ~~* '%yang%'::text) OR (body ~~* '%yang%'::text))
                     Rows Removed by Filter: 2545399
                     Buffers: shared hit=2560746 read=1869965
 Planning:
   Buffers: shared hit=87 read=31
 Planning Time: 5.852 ms
 JIT:
   Functions: 13
   Options: Inlining true, Optimization true, Expressions true, Deforming true
   Timing: Generation 1.164 ms (Deform 0.472 ms), Inlining 129.339 ms, Optimization 38.235 ms, Emission 38.819 ms, Total 207.557 ms
 Execution Time: 82297.187 ms
(24 rows)

```

## s2_yang — warm

```text
SET
                                                                    QUERY PLAN                                                                     
---------------------------------------------------------------------------------------------------------------------------------------------------
 Limit  (cost=1708259.11..1708261.45 rows=20 width=65) (actual time=84672.684..84686.104 rows=20 loops=1)
   Buffers: shared hit=2560835 read=1869964
   ->  Gather Merge  (cost=1708259.11..1816629.01 rows=928820 width=65) (actual time=84601.934..84615.351 rows=20 loops=1)
         Workers Planned: 2
         Workers Launched: 2
         Buffers: shared hit=2560835 read=1869964
         ->  Sort  (cost=1707259.09..1708420.11 rows=464410 width=65) (actual time=84582.820..84582.825 rows=16 loops=3)
               Sort Key: created_at DESC, id DESC
               Sort Method: top-N heapsort  Memory: 29kB
               Buffers: shared hit=2560835 read=1869964
               Worker 0:  Sort Method: top-N heapsort  Memory: 29kB
               Worker 1:  Sort Method: top-N heapsort  Memory: 29kB
               ->  Parallel Seq Scan on articles  (cost=0.00..1694901.31 rows=464410 width=65) (actual time=58.628..84341.856 rows=787934 loops=3)
                     Filter: ((title ~~* '%yang%'::text) OR (body ~~* '%yang%'::text))
                     Rows Removed by Filter: 2545399
                     Buffers: shared hit=2560747 read=1869964
 Planning:
   Buffers: shared hit=87 read=31
 Planning Time: 5.753 ms
 JIT:
   Functions: 13
   Options: Inlining true, Optimization true, Expressions true, Deforming true
   Timing: Generation 1.408 ms (Deform 0.540 ms), Inlining 146.611 ms, Optimization 47.579 ms, Emission 44.844 ms, Total 240.442 ms
 Execution Time: 84705.105 ms
(24 rows)

```

## s3_ekonomi_growth — cold

```text
SET
                                                                           QUERY PLAN                                                                            
-----------------------------------------------------------------------------------------------------------------------------------------------------------------
 Limit  (cost=1717458.29..1717460.63 rows=20 width=65) (actual time=110289.361..110299.743 rows=20 loops=1)
   Buffers: shared hit=3697368 read=1869991
   ->  Gather Merge  (cost=1717458.29..1723379.31 rows=50748 width=65) (actual time=110225.134..110235.512 rows=20 loops=1)
         Workers Planned: 2
         Workers Launched: 2
         Buffers: shared hit=3697368 read=1869991
         ->  Sort  (cost=1716458.27..1716521.70 rows=25374 width=65) (actual time=110208.444..110208.447 rows=16 loops=3)
               Sort Key: created_at DESC, id DESC
               Sort Method: top-N heapsort  Memory: 29kB
               Buffers: shared hit=3697368 read=1869991
               Worker 0:  Sort Method: top-N heapsort  Memory: 29kB
               Worker 1:  Sort Method: top-N heapsort  Memory: 29kB
               ->  Parallel Seq Scan on articles  (cost=0.00..1715783.07 rows=25374 width=65) (actual time=49.173..110155.720 rows=60937 loops=3)
                     Filter: (((title ~~* '%ekonomi%'::text) OR (body ~~* '%ekonomi%'::text)) AND ((title ~~* '%growth%'::text) OR (body ~~* '%growth%'::text)))
                     Rows Removed by Filter: 3272397
                     Buffers: shared hit=3697280 read=1869991
 Planning:
   Buffers: shared hit=87 read=31
 Planning Time: 6.621 ms
 JIT:
   Functions: 13
   Options: Inlining true, Optimization true, Expressions true, Deforming true
   Timing: Generation 1.579 ms (Deform 0.501 ms), Inlining 114.551 ms, Optimization 41.856 ms, Emission 42.800 ms, Total 200.786 ms
 Execution Time: 110316.815 ms
(24 rows)

```

## s3_ekonomi_growth — warm

```text
SET
                                                                           QUERY PLAN                                                                            
-----------------------------------------------------------------------------------------------------------------------------------------------------------------
 Limit  (cost=1717458.29..1717460.63 rows=20 width=65) (actual time=113876.037..113888.606 rows=20 loops=1)
   Buffers: shared hit=3697371 read=1869988
   ->  Gather Merge  (cost=1717458.29..1723379.31 rows=50748 width=65) (actual time=113807.920..113820.486 rows=20 loops=1)
         Workers Planned: 2
         Workers Launched: 2
         Buffers: shared hit=3697371 read=1869988
         ->  Sort  (cost=1716458.27..1716521.70 rows=25374 width=65) (actual time=113790.711..113790.713 rows=15 loops=3)
               Sort Key: created_at DESC, id DESC
               Sort Method: top-N heapsort  Memory: 29kB
               Buffers: shared hit=3697371 read=1869988
               Worker 0:  Sort Method: top-N heapsort  Memory: 29kB
               Worker 1:  Sort Method: top-N heapsort  Memory: 29kB
               ->  Parallel Seq Scan on articles  (cost=0.00..1715783.07 rows=25374 width=65) (actual time=54.493..113735.826 rows=60937 loops=3)
                     Filter: (((title ~~* '%ekonomi%'::text) OR (body ~~* '%ekonomi%'::text)) AND ((title ~~* '%growth%'::text) OR (body ~~* '%growth%'::text)))
                     Rows Removed by Filter: 3272397
                     Buffers: shared hit=3697283 read=1869988
 Planning:
   Buffers: shared hit=88 read=30
 Planning Time: 7.165 ms
 JIT:
   Functions: 13
   Options: Inlining true, Optimization true, Expressions true, Deforming true
   Timing: Generation 1.488 ms (Deform 0.500 ms), Inlining 122.956 ms, Optimization 44.820 ms, Emission 46.053 ms, Total 215.318 ms
 Execution Time: 113906.016 ms
(24 rows)

```

## s4_yang_author — cold

```text
SET
                                                                    QUERY PLAN                                                                     
---------------------------------------------------------------------------------------------------------------------------------------------------
 Limit  (cost=1710047.50..1710049.83 rows=20 width=65) (actual time=29468.713..29479.065 rows=20 loops=1)
   Buffers: shared hit=683185 read=1789581
   ->  Gather Merge  (cost=1710047.50..1742540.50 rows=278492 width=65) (actual time=29396.015..29406.364 rows=20 loops=1)
         Workers Planned: 2
         Workers Launched: 2
         Buffers: shared hit=683185 read=1789581
         ->  Sort  (cost=1709047.48..1709395.59 rows=139246 width=65) (actual time=29377.519..29377.521 rows=14 loops=3)
               Sort Key: created_at DESC, id DESC
               Sort Method: top-N heapsort  Memory: 29kB
               Buffers: shared hit=683185 read=1789581
               Worker 0:  Sort Method: top-N heapsort  Memory: 29kB
               Worker 1:  Sort Method: top-N heapsort  Memory: 29kB
               ->  Parallel Seq Scan on articles  (cost=0.00..1705342.19 rows=139246 width=65) (actual time=55.781..29298.097 rows=236579 loops=3)
                     Filter: ((author_id = 1) AND ((title ~~* '%yang%'::text) OR (body ~~* '%yang%'::text)))
                     Rows Removed by Filter: 3096754
                     Buffers: shared hit=683097 read=1789581
 Planning:
   Buffers: shared hit=94 read=32
 Planning Time: 5.329 ms
 JIT:
   Functions: 13
   Options: Inlining true, Optimization true, Expressions true, Deforming true
   Timing: Generation 1.512 ms (Deform 0.524 ms), Inlining 147.019 ms, Optimization 47.954 ms, Emission 42.378 ms, Total 238.862 ms
 Execution Time: 29496.348 ms
(24 rows)

```

## s4_yang_author — warm

```text
SET
                                                                    QUERY PLAN                                                                     
---------------------------------------------------------------------------------------------------------------------------------------------------
 Limit  (cost=1710047.50..1710049.83 rows=20 width=65) (actual time=29690.411..29701.278 rows=20 loops=1)
   Buffers: shared hit=683188 read=1789578
   ->  Gather Merge  (cost=1710047.50..1742540.50 rows=278492 width=65) (actual time=29615.364..29626.228 rows=20 loops=1)
         Workers Planned: 2
         Workers Launched: 2
         Buffers: shared hit=683188 read=1789578
         ->  Sort  (cost=1709047.48..1709395.59 rows=139246 width=65) (actual time=29598.424..29598.426 rows=15 loops=3)
               Sort Key: created_at DESC, id DESC
               Sort Method: top-N heapsort  Memory: 29kB
               Buffers: shared hit=683188 read=1789578
               Worker 0:  Sort Method: top-N heapsort  Memory: 29kB
               Worker 1:  Sort Method: top-N heapsort  Memory: 29kB
               ->  Parallel Seq Scan on articles  (cost=0.00..1705342.19 rows=139246 width=65) (actual time=53.307..29518.659 rows=236579 loops=3)
                     Filter: ((author_id = 1) AND ((title ~~* '%yang%'::text) OR (body ~~* '%yang%'::text)))
                     Rows Removed by Filter: 3096754
                     Buffers: shared hit=683100 read=1789578
 Planning:
   Buffers: shared hit=94 read=32
 Planning Time: 5.311 ms
 JIT:
   Functions: 13
   Options: Inlining true, Optimization true, Expressions true, Deforming true
   Timing: Generation 1.140 ms (Deform 0.417 ms), Inlining 140.354 ms, Optimization 45.295 ms, Emission 46.864 ms, Total 233.653 ms
 Execution Time: 29718.214 ms
(24 rows)

```
