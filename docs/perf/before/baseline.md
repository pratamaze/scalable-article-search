# Baseline sebelum index — 3.P7

PostgreSQL 17.12, TCP 127.0.0.1:5432/article, 10.000.000 artikel, 100.000 author, seed 42; index artikel hanya articles_pkey. `shared_buffers=128MB`; ukuran blok 8192 byte. Query: `sql/experiments/baseline.sql`, timeout 10 menit. Cursor keyset berasal dari artikel id 5000000; author kecil bernama wawan permana (mencakup semua ID dengan nama tersebut), syndication id 1, john haryanto 16 ID.

Setiap query menjalani satu cold setelah restart container PostgreSQL lalu tiga warm berturut-turut. Cold mengosongkan shared buffers PostgreSQL; cache OS tidak dikosongkan. Shared read diambil dari node root (blok), bukan penjumlahan child; median warm memakai tiga hasil. Durasi berasal dari `Execution Time` EXPLAIN, bukan waktu jaringan.

| Query | Jenis scan pada cold | Cold (ms) | Median warm (ms) | Shared read cold / median warm (blok) |
|---|---|---:|---:|---:|
| listing_first | Parallel Seq Scan | 9858.004 | 9646.439 | 1632255 / 1632062 |
| listing_next | Parallel Seq Scan | 10068.780 | 9613.195 | 1632255 / 1632062 |
| listing_offset_10000 | Parallel Seq Scan | 9789.078 | 9731.851 | 1632255 / 1632062 |
| listing_offset_1000000 | Parallel Seq Scan | 12333.606 | 12307.833 | 1632255 / 1632063 |
| author_small | Parallel Seq Scan,Seq Scan | 9940.734 | 9738.341 | 1633031 / 1632063 |
| author_syndication | Parallel Seq Scan,Seq Scan | 9991.107 | 9868.079 | 1633031 / 1632062 |
| author_duplicate_name | Parallel Seq Scan,Seq Scan | 9934.057 | 9670.905 | 1633031 / 1632063 |

Semua cold plan membaca articles dengan parallel sequential scan. OFFSET 1 juta memiliki median warm lebih tinggi daripada halaman pertama pada pengukuran ini; ini observasi pada dataset dan konfigurasi tersebut, bukan jaminan untuk konfigurasi lain. Nama author kecil dicocokkan berdasarkan nama, sehingga dapat mencakup lebih dari satu ID.

## Output EXPLAIN asli


### listing_first — cold

```text
SET
                                                                     QUERY PLAN                                                                     
----------------------------------------------------------------------------------------------------------------------------------------------------
 Limit  (cost=1786150.84..1786153.17 rows=20 width=65) (actual time=9798.914..9814.461 rows=20 loops=1)
   Buffers: shared hit=89 read=1632255
   ->  Gather Merge  (cost=1786150.84..2760701.48 rows=8352708 width=65) (actual time=9719.552..9735.094 rows=20 loops=1)
         Workers Planned: 2
         Workers Launched: 2
         Buffers: shared hit=89 read=1632255
         ->  Sort  (cost=1785150.82..1795591.70 rows=4176354 width=65) (actual time=9703.336..9703.339 rows=16 loops=3)
               Sort Key: created_at DESC, id DESC
               Sort Method: top-N heapsort  Memory: 29kB
               Buffers: shared hit=89 read=1632255
               Worker 0:  Sort Method: top-N heapsort  Memory: 29kB
               Worker 1:  Sort Method: top-N heapsort  Memory: 29kB
               ->  Parallel Seq Scan on articles  (cost=0.00..1674019.54 rows=4176354 width=65) (actual time=35.074..9205.021 rows=3333333 loops=3)
                     Buffers: shared hit=1 read=1632255
 Planning:
   Buffers: shared hit=47 read=8
 Planning Time: 1.093 ms
 JIT:
   Functions: 7
   Options: Inlining true, Optimization true, Expressions true, Deforming true
   Timing: Generation 0.568 ms (Deform 0.266 ms), Inlining 110.802 ms, Optimization 37.981 ms, Emission 34.373 ms, Total 183.724 ms
 Execution Time: 9858.004 ms
(22 rows)

```

### listing_first — warm1

```text
SET
                                                                     QUERY PLAN                                                                     
----------------------------------------------------------------------------------------------------------------------------------------------------
 Limit  (cost=1786150.84..1786153.17 rows=20 width=65) (actual time=9652.802..9659.513 rows=20 loops=1)
   Buffers: shared hit=186 read=1632158
   ->  Gather Merge  (cost=1786150.84..2760701.48 rows=8352708 width=65) (actual time=9605.866..9612.573 rows=20 loops=1)
         Workers Planned: 2
         Workers Launched: 2
         Buffers: shared hit=186 read=1632158
         ->  Sort  (cost=1785150.82..1795591.70 rows=4176354 width=65) (actual time=9589.992..9589.994 rows=16 loops=3)
               Sort Key: created_at DESC, id DESC
               Sort Method: top-N heapsort  Memory: 29kB
               Buffers: shared hit=186 read=1632158
               Worker 0:  Sort Method: top-N heapsort  Memory: 29kB
               Worker 1:  Sort Method: top-N heapsort  Memory: 28kB
               ->  Parallel Seq Scan on articles  (cost=0.00..1674019.54 rows=4176354 width=65) (actual time=35.982..9086.686 rows=3333333 loops=3)
                     Buffers: shared hit=98 read=1632158
 Planning:
   Buffers: shared hit=55
 Planning Time: 0.225 ms
 JIT:
   Functions: 7
   Options: Inlining true, Optimization true, Expressions true, Deforming true
   Timing: Generation 0.418 ms (Deform 0.234 ms), Inlining 111.924 ms, Optimization 19.461 ms, Emission 22.966 ms, Total 154.768 ms
 Execution Time: 9685.426 ms
(22 rows)

```

### listing_first — warm2

```text
SET
                                                                     QUERY PLAN                                                                     
----------------------------------------------------------------------------------------------------------------------------------------------------
 Limit  (cost=1786150.84..1786153.17 rows=20 width=65) (actual time=9577.776..9586.975 rows=20 loops=1)
   Buffers: shared hit=282 read=1632062
   ->  Gather Merge  (cost=1786150.84..2760701.48 rows=8352708 width=65) (actual time=9527.288..9536.485 rows=20 loops=1)
         Workers Planned: 2
         Workers Launched: 2
         Buffers: shared hit=282 read=1632062
         ->  Sort  (cost=1785150.82..1795591.70 rows=4176354 width=65) (actual time=9511.041..9511.043 rows=16 loops=3)
               Sort Key: created_at DESC, id DESC
               Sort Method: top-N heapsort  Memory: 29kB
               Buffers: shared hit=282 read=1632062
               Worker 0:  Sort Method: top-N heapsort  Memory: 29kB
               Worker 1:  Sort Method: top-N heapsort  Memory: 28kB
               ->  Parallel Seq Scan on articles  (cost=0.00..1674019.54 rows=4176354 width=65) (actual time=36.846..9013.643 rows=3333333 loops=3)
                     Buffers: shared hit=194 read=1632062
 Planning:
   Buffers: shared hit=55
 Planning Time: 0.280 ms
 JIT:
   Functions: 7
   Options: Inlining true, Optimization true, Expressions true, Deforming true
   Timing: Generation 0.861 ms (Deform 0.540 ms), Inlining 114.206 ms, Optimization 20.920 ms, Emission 25.002 ms, Total 160.989 ms
 Execution Time: 9608.962 ms
(22 rows)

```

### listing_first — warm3

```text
SET
                                                                     QUERY PLAN                                                                     
----------------------------------------------------------------------------------------------------------------------------------------------------
 Limit  (cost=1786150.84..1786153.17 rows=20 width=65) (actual time=9620.590..9627.798 rows=20 loops=1)
   Buffers: shared hit=378 read=1631966
   ->  Gather Merge  (cost=1786150.84..2760701.48 rows=8352708 width=65) (actual time=9570.980..9578.186 rows=20 loops=1)
         Workers Planned: 2
         Workers Launched: 2
         Buffers: shared hit=378 read=1631966
         ->  Sort  (cost=1785150.82..1795591.70 rows=4176354 width=65) (actual time=9554.463..9554.465 rows=17 loops=3)
               Sort Key: created_at DESC, id DESC
               Sort Method: top-N heapsort  Memory: 29kB
               Buffers: shared hit=378 read=1631966
               Worker 0:  Sort Method: top-N heapsort  Memory: 29kB
               Worker 1:  Sort Method: top-N heapsort  Memory: 28kB
               ->  Parallel Seq Scan on articles  (cost=0.00..1674019.54 rows=4176354 width=65) (actual time=39.227..9049.024 rows=3333333 loops=3)
                     Buffers: shared hit=290 read=1631966
 Planning:
   Buffers: shared hit=55
 Planning Time: 0.234 ms
 JIT:
   Functions: 7
   Options: Inlining true, Optimization true, Expressions true, Deforming true
   Timing: Generation 0.492 ms (Deform 0.281 ms), Inlining 113.786 ms, Optimization 24.203 ms, Emission 25.103 ms, Total 163.584 ms
 Execution Time: 9646.439 ms
(22 rows)

```

### listing_next — cold

```text
SET
                                                                     QUERY PLAN                                                                     
----------------------------------------------------------------------------------------------------------------------------------------------------
 Limit  (cost=1777305.30..1777307.64 rows=20 width=65) (actual time=10036.215..10050.228 rows=20 loops=1)
   Buffers: shared hit=31 read=1632255
   ->  Gather Merge  (cost=1777305.30..2491166.38 rows=6118382 width=65) (actual time=9970.194..9984.204 rows=20 loops=1)
         Workers Planned: 2
         Workers Launched: 2
         Buffers: shared hit=31 read=1632255
         ->  Sort  (cost=1776305.28..1783953.26 rows=3059191 width=65) (actual time=9952.974..9952.976 rows=15 loops=3)
               Sort Key: created_at DESC, id DESC
               Sort Method: top-N heapsort  Memory: 28kB
               Buffers: shared hit=31 read=1632255
               Worker 0:  Sort Method: top-N heapsort  Memory: 29kB
               Worker 1:  Sort Method: top-N heapsort  Memory: 29kB
               ->  Parallel Seq Scan on articles  (cost=0.00..1694901.31 rows=3059191 width=65) (actual time=56.318..9572.392 rows=2437556 loops=3)
                     Filter: (ROW(created_at, id) < ROW('2026-10-08 22:13:18.635808+00'::timestamp with time zone, 5000000))
                     Rows Removed by Filter: 895777
                     Buffers: shared hit=1 read=1632255
 Planning:
   Buffers: shared hit=50 read=5
 Planning Time: 0.867 ms
 JIT:
   Functions: 13
   Options: Inlining true, Optimization true, Expressions true, Deforming true
   Timing: Generation 1.469 ms (Deform 0.499 ms), Inlining 138.392 ms, Optimization 46.536 ms, Emission 49.696 ms, Total 236.092 ms
 Execution Time: 10068.780 ms
(24 rows)

```

### listing_next — warm1

```text
SET
                                                                     QUERY PLAN                                                                     
----------------------------------------------------------------------------------------------------------------------------------------------------
 Limit  (cost=1777305.30..1777307.64 rows=20 width=65) (actual time=9573.357..9580.956 rows=20 loops=1)
   Buffers: shared hit=128 read=1632158
   ->  Gather Merge  (cost=1777305.30..2491166.38 rows=6118382 width=65) (actual time=9512.336..9519.932 rows=20 loops=1)
         Workers Planned: 2
         Workers Launched: 2
         Buffers: shared hit=128 read=1632158
         ->  Sort  (cost=1776305.28..1783953.26 rows=3059191 width=65) (actual time=9497.595..9497.597 rows=16 loops=3)
               Sort Key: created_at DESC, id DESC
               Sort Method: top-N heapsort  Memory: 28kB
               Buffers: shared hit=128 read=1632158
               Worker 0:  Sort Method: top-N heapsort  Memory: 28kB
               Worker 1:  Sort Method: top-N heapsort  Memory: 28kB
               ->  Parallel Seq Scan on articles  (cost=0.00..1694901.31 rows=3059191 width=65) (actual time=51.212..9127.417 rows=2437556 loops=3)
                     Filter: (ROW(created_at, id) < ROW('2026-10-08 22:13:18.635808+00'::timestamp with time zone, 5000000))
                     Rows Removed by Filter: 895777
                     Buffers: shared hit=98 read=1632158
 Planning:
   Buffers: shared hit=55
 Planning Time: 0.268 ms
 JIT:
   Functions: 13
   Options: Inlining true, Optimization true, Expressions true, Deforming true
   Timing: Generation 0.997 ms (Deform 0.410 ms), Inlining 124.361 ms, Optimization 39.168 ms, Emission 46.241 ms, Total 210.766 ms
 Execution Time: 9604.724 ms
(24 rows)

```

### listing_next — warm2

```text
SET
                                                                     QUERY PLAN                                                                     
----------------------------------------------------------------------------------------------------------------------------------------------------
 Limit  (cost=1777305.30..1777307.64 rows=20 width=65) (actual time=9584.312..9592.514 rows=20 loops=1)
   Buffers: shared hit=224 read=1632062
   ->  Gather Merge  (cost=1777305.30..2491166.38 rows=6118382 width=65) (actual time=9525.671..9533.870 rows=20 loops=1)
         Workers Planned: 2
         Workers Launched: 2
         Buffers: shared hit=224 read=1632062
         ->  Sort  (cost=1776305.28..1783953.26 rows=3059191 width=65) (actual time=9510.253..9510.255 rows=15 loops=3)
               Sort Key: created_at DESC, id DESC
               Sort Method: top-N heapsort  Memory: 28kB
               Buffers: shared hit=224 read=1632062
               Worker 0:  Sort Method: top-N heapsort  Memory: 28kB
               Worker 1:  Sort Method: top-N heapsort  Memory: 28kB
               ->  Parallel Seq Scan on articles  (cost=0.00..1694901.31 rows=3059191 width=65) (actual time=59.863..9142.441 rows=2437556 loops=3)
                     Filter: (ROW(created_at, id) < ROW('2026-10-08 22:13:18.635808+00'::timestamp with time zone, 5000000))
                     Rows Removed by Filter: 895777
                     Buffers: shared hit=194 read=1632062
 Planning:
   Buffers: shared hit=55
 Planning Time: 0.273 ms
 JIT:
   Functions: 13
   Options: Inlining true, Optimization true, Expressions true, Deforming true
   Timing: Generation 1.001 ms (Deform 0.415 ms), Inlining 138.780 ms, Optimization 47.823 ms, Emission 46.706 ms, Total 234.310 ms
 Execution Time: 9613.195 ms
(24 rows)

```

### listing_next — warm3

```text
SET
                                                                     QUERY PLAN                                                                     
----------------------------------------------------------------------------------------------------------------------------------------------------
 Limit  (cost=1777305.30..1777307.64 rows=20 width=65) (actual time=9669.838..9677.054 rows=20 loops=1)
   Buffers: shared hit=320 read=1631966
   ->  Gather Merge  (cost=1777305.30..2491166.38 rows=6118382 width=65) (actual time=9610.540..9617.753 rows=20 loops=1)
         Workers Planned: 2
         Workers Launched: 2
         Buffers: shared hit=320 read=1631966
         ->  Sort  (cost=1776305.28..1783953.26 rows=3059191 width=65) (actual time=9594.138..9594.140 rows=15 loops=3)
               Sort Key: created_at DESC, id DESC
               Sort Method: top-N heapsort  Memory: 28kB
               Buffers: shared hit=320 read=1631966
               Worker 0:  Sort Method: top-N heapsort  Memory: 28kB
               Worker 1:  Sort Method: top-N heapsort  Memory: 29kB
               ->  Parallel Seq Scan on articles  (cost=0.00..1694901.31 rows=3059191 width=65) (actual time=52.019..9224.833 rows=2437556 loops=3)
                     Filter: (ROW(created_at, id) < ROW('2026-10-08 22:13:18.635808+00'::timestamp with time zone, 5000000))
                     Rows Removed by Filter: 895777
                     Buffers: shared hit=290 read=1631966
 Planning:
   Buffers: shared hit=55
 Planning Time: 0.274 ms
 JIT:
   Functions: 13
   Options: Inlining true, Optimization true, Expressions true, Deforming true
   Timing: Generation 1.441 ms (Deform 0.576 ms), Inlining 120.606 ms, Optimization 42.968 ms, Emission 46.981 ms, Total 211.996 ms
 Execution Time: 9695.596 ms
(24 rows)

```

### listing_offset_10000 — cold

```text
SET
                                                                     QUERY PLAN                                                                     
----------------------------------------------------------------------------------------------------------------------------------------------------
 Limit  (cost=1974599.23..1974601.56 rows=20 width=65) (actual time=9752.486..9771.620 rows=20 loops=1)
   Buffers: shared hit=89 read=1632255
   ->  Gather Merge  (cost=1973432.48..2947983.12 rows=8352708 width=65) (actual time=9704.246..9725.156 rows=10020 loops=1)
         Workers Planned: 2
         Workers Launched: 2
         Buffers: shared hit=89 read=1632255
         ->  Sort  (cost=1972432.45..1982873.34 rows=4176354 width=65) (actual time=9689.073..9689.553 rows=3721 loops=3)
               Sort Key: created_at DESC, id DESC
               Sort Method: top-N heapsort  Memory: 2703kB
               Buffers: shared hit=89 read=1632255
               Worker 0:  Sort Method: top-N heapsort  Memory: 2686kB
               Worker 1:  Sort Method: top-N heapsort  Memory: 2685kB
               ->  Parallel Seq Scan on articles  (cost=0.00..1674019.54 rows=4176354 width=65) (actual time=38.450..9151.482 rows=3333333 loops=3)
                     Buffers: shared hit=1 read=1632255
 Planning:
   Buffers: shared hit=47 read=8
 Planning Time: 0.778 ms
 JIT:
   Functions: 8
   Options: Inlining true, Optimization true, Expressions true, Deforming true
   Timing: Generation 0.534 ms (Deform 0.290 ms), Inlining 114.536 ms, Optimization 19.930 ms, Emission 21.977 ms, Total 156.977 ms
 Execution Time: 9789.078 ms
(22 rows)

```

### listing_offset_10000 — warm1

```text
SET
                                                                     QUERY PLAN                                                                     
----------------------------------------------------------------------------------------------------------------------------------------------------
 Limit  (cost=1974599.23..1974601.56 rows=20 width=65) (actual time=9738.864..9746.550 rows=20 loops=1)
   Buffers: shared hit=186 read=1632158
   ->  Gather Merge  (cost=1973432.48..2947983.12 rows=8352708 width=65) (actual time=9681.838..9691.303 rows=10020 loops=1)
         Workers Planned: 2
         Workers Launched: 2
         Buffers: shared hit=186 read=1632158
         ->  Sort  (cost=1972432.45..1982873.34 rows=4176354 width=65) (actual time=9664.849..9665.312 rows=3759 loops=3)
               Sort Key: created_at DESC, id DESC
               Sort Method: top-N heapsort  Memory: 2701kB
               Buffers: shared hit=186 read=1632158
               Worker 0:  Sort Method: top-N heapsort  Memory: 2694kB
               Worker 1:  Sort Method: top-N heapsort  Memory: 2697kB
               ->  Parallel Seq Scan on articles  (cost=0.00..1674019.54 rows=4176354 width=65) (actual time=39.661..9121.774 rows=3333333 loops=3)
                     Buffers: shared hit=98 read=1632158
 Planning:
   Buffers: shared hit=55
 Planning Time: 0.261 ms
 JIT:
   Functions: 8
   Options: Inlining true, Optimization true, Expressions true, Deforming true
   Timing: Generation 0.569 ms (Deform 0.304 ms), Inlining 125.774 ms, Optimization 22.262 ms, Emission 24.988 ms, Total 173.592 ms
 Execution Time: 9769.524 ms
(22 rows)

```

### listing_offset_10000 — warm2

```text
SET
                                                                     QUERY PLAN                                                                     
----------------------------------------------------------------------------------------------------------------------------------------------------
 Limit  (cost=1974599.23..1974601.56 rows=20 width=65) (actual time=9700.541..9708.023 rows=20 loops=1)
   Buffers: shared hit=282 read=1632062
   ->  Gather Merge  (cost=1973432.48..2947983.12 rows=8352708 width=65) (actual time=9646.322..9655.614 rows=10020 loops=1)
         Workers Planned: 2
         Workers Launched: 2
         Buffers: shared hit=282 read=1632062
         ->  Sort  (cost=1972432.45..1982873.34 rows=4176354 width=65) (actual time=9629.896..9630.331 rows=3739 loops=3)
               Sort Key: created_at DESC, id DESC
               Sort Method: top-N heapsort  Memory: 2699kB
               Buffers: shared hit=282 read=1632062
               Worker 0:  Sort Method: top-N heapsort  Memory: 2696kB
               Worker 1:  Sort Method: top-N heapsort  Memory: 2697kB
               ->  Parallel Seq Scan on articles  (cost=0.00..1674019.54 rows=4176354 width=65) (actual time=41.577..9096.506 rows=3333333 loops=3)
                     Buffers: shared hit=194 read=1632062
 Planning:
   Buffers: shared hit=55
 Planning Time: 0.331 ms
 JIT:
   Functions: 8
   Options: Inlining true, Optimization true, Expressions true, Deforming true
   Timing: Generation 0.618 ms (Deform 0.316 ms), Inlining 123.071 ms, Optimization 25.155 ms, Emission 23.682 ms, Total 172.526 ms
 Execution Time: 9731.851 ms
(22 rows)

```

### listing_offset_10000 — warm3

```text
SET
                                                                     QUERY PLAN                                                                     
----------------------------------------------------------------------------------------------------------------------------------------------------
 Limit  (cost=1974599.23..1974601.56 rows=20 width=65) (actual time=9609.328..9616.886 rows=20 loops=1)
   Buffers: shared hit=378 read=1631966
   ->  Gather Merge  (cost=1973432.48..2947983.12 rows=8352708 width=65) (actual time=9557.826..9567.377 rows=10020 loops=1)
         Workers Planned: 2
         Workers Launched: 2
         Buffers: shared hit=378 read=1631966
         ->  Sort  (cost=1972432.45..1982873.34 rows=4176354 width=65) (actual time=9541.990..9542.447 rows=3730 loops=3)
               Sort Key: created_at DESC, id DESC
               Sort Method: top-N heapsort  Memory: 2699kB
               Buffers: shared hit=378 read=1631966
               Worker 0:  Sort Method: top-N heapsort  Memory: 2690kB
               Worker 1:  Sort Method: top-N heapsort  Memory: 2698kB
               ->  Parallel Seq Scan on articles  (cost=0.00..1674019.54 rows=4176354 width=65) (actual time=38.164..9013.299 rows=3333333 loops=3)
                     Buffers: shared hit=290 read=1631966
 Planning:
   Buffers: shared hit=55
 Planning Time: 0.231 ms
 JIT:
   Functions: 8
   Options: Inlining true, Optimization true, Expressions true, Deforming true
   Timing: Generation 0.483 ms (Deform 0.259 ms), Inlining 114.138 ms, Optimization 20.820 ms, Emission 23.672 ms, Total 159.113 ms
 Execution Time: 9635.912 ms
(22 rows)

```

### listing_offset_1000000 — cold

```text
SET
                                                                     QUERY PLAN                                                                     
----------------------------------------------------------------------------------------------------------------------------------------------------
 Limit  (cost=2593558.11..2593560.44 rows=20 width=65) (actual time=12222.429..12279.405 rows=20 loops=1)
   Buffers: shared hit=89 read=1632255, temp read=107557 written=194591
   ->  Gather Merge  (cost=2476883.30..3451433.94 rows=8352708 width=65) (actual time=11961.272..12205.358 rows=1000020 loops=1)
         Workers Planned: 2
         Workers Launched: 2
         Buffers: shared hit=89 read=1632255, temp read=107557 written=194591
         ->  Sort  (cost=2475883.27..2486324.16 rows=4176354 width=65) (actual time=11939.972..11994.284 rows=333696 loops=3)
               Sort Key: created_at DESC, id DESC
               Sort Method: external merge  Disk: 260880kB
               Buffers: shared hit=89 read=1632255, temp read=107557 written=194591
               Worker 0:  Sort Method: external merge  Disk: 256472kB
               Worker 1:  Sort Method: external merge  Disk: 259616kB
               ->  Parallel Seq Scan on articles  (cost=0.00..1674019.54 rows=4176354 width=65) (actual time=37.204..9284.678 rows=3333333 loops=3)
                     Buffers: shared hit=1 read=1632255
 Planning:
   Buffers: shared hit=47 read=8
 Planning Time: 0.945 ms
 JIT:
   Functions: 8
   Options: Inlining true, Optimization true, Expressions true, Deforming true
   Timing: Generation 0.635 ms (Deform 0.332 ms), Inlining 108.917 ms, Optimization 23.566 ms, Emission 21.773 ms, Total 154.890 ms
 Execution Time: 12333.606 ms
(22 rows)

```

### listing_offset_1000000 — warm1

```text
SET
                                                                     QUERY PLAN                                                                     
----------------------------------------------------------------------------------------------------------------------------------------------------
 Limit  (cost=2593558.11..2593560.44 rows=20 width=65) (actual time=12212.819..12252.929 rows=20 loops=1)
   Buffers: shared hit=185 read=1632159, temp read=107463 written=194589
   ->  Gather Merge  (cost=2476883.30..3451433.94 rows=8352708 width=65) (actual time=11940.310..12167.672 rows=1000020 loops=1)
         Workers Planned: 2
         Workers Launched: 2
         Buffers: shared hit=185 read=1632159, temp read=107463 written=194589
         ->  Sort  (cost=2475883.27..2486324.16 rows=4176354 width=65) (actual time=11891.142..11945.640 rows=333719 loops=3)
               Sort Key: created_at DESC, id DESC
               Sort Method: external merge  Disk: 260624kB
               Buffers: shared hit=185 read=1632159, temp read=107463 written=194589
               Worker 0:  Sort Method: external merge  Disk: 257920kB
               Worker 1:  Sort Method: external merge  Disk: 258424kB
               ->  Parallel Seq Scan on articles  (cost=0.00..1674019.54 rows=4176354 width=65) (actual time=42.713..9086.970 rows=3333333 loops=3)
                     Buffers: shared hit=97 read=1632159
 Planning:
   Buffers: shared hit=55
 Planning Time: 0.572 ms
 JIT:
   Functions: 8
   Options: Inlining true, Optimization true, Expressions true, Deforming true
   Timing: Generation 0.592 ms (Deform 0.319 ms), Inlining 125.375 ms, Optimization 29.509 ms, Emission 23.675 ms, Total 179.152 ms
 Execution Time: 12307.833 ms
(22 rows)

```

### listing_offset_1000000 — warm2

```text
SET
                                                                     QUERY PLAN                                                                     
----------------------------------------------------------------------------------------------------------------------------------------------------
 Limit  (cost=2593558.11..2593560.44 rows=20 width=65) (actual time=12171.379..12217.718 rows=20 loops=1)
   Buffers: shared hit=281 read=1632063, temp read=107555 written=194589
   ->  Gather Merge  (cost=2476883.30..3451433.94 rows=8352708 width=65) (actual time=11911.657..12143.373 rows=1000020 loops=1)
         Workers Planned: 2
         Workers Launched: 2
         Buffers: shared hit=281 read=1632063, temp read=107555 written=194589
         ->  Sort  (cost=2475883.27..2486324.16 rows=4176354 width=65) (actual time=11870.784..11925.983 rows=333735 loops=3)
               Sort Key: created_at DESC, id DESC
               Sort Method: external merge  Disk: 260720kB
               Buffers: shared hit=281 read=1632063, temp read=107555 written=194589
               Worker 0:  Sort Method: external merge  Disk: 260256kB
               Worker 1:  Sort Method: external merge  Disk: 255976kB
               ->  Parallel Seq Scan on articles  (cost=0.00..1674019.54 rows=4176354 width=65) (actual time=38.190..9074.807 rows=3333333 loops=3)
                     Buffers: shared hit=193 read=1632063
 Planning:
   Buffers: shared hit=55
 Planning Time: 0.266 ms
 JIT:
   Functions: 8
   Options: Inlining true, Optimization true, Expressions true, Deforming true
   Timing: Generation 0.623 ms (Deform 0.353 ms), Inlining 110.529 ms, Optimization 21.226 ms, Emission 21.958 ms, Total 154.336 ms
 Execution Time: 12268.852 ms
(22 rows)

```

### listing_offset_1000000 — warm3

```text
SET
                                                                     QUERY PLAN                                                                     
----------------------------------------------------------------------------------------------------------------------------------------------------
 Limit  (cost=2593558.11..2593560.44 rows=20 width=65) (actual time=12340.754..12390.961 rows=20 loops=1)
   Buffers: shared hit=377 read=1631967, temp read=107555 written=194589
   ->  Gather Merge  (cost=2476883.30..3451433.94 rows=8352708 width=65) (actual time=12069.466..12314.852 rows=1000020 loops=1)
         Workers Planned: 2
         Workers Launched: 2
         Buffers: shared hit=377 read=1631967, temp read=107555 written=194589
         ->  Sort  (cost=2475883.27..2486324.16 rows=4176354 width=65) (actual time=12018.879..12080.410 rows=333735 loops=3)
               Sort Key: created_at DESC, id DESC
               Sort Method: external merge  Disk: 260152kB
               Buffers: shared hit=377 read=1631967, temp read=107555 written=194589
               Worker 0:  Sort Method: external merge  Disk: 257240kB
               Worker 1:  Sort Method: external merge  Disk: 259560kB
               ->  Parallel Seq Scan on articles  (cost=0.00..1674019.54 rows=4176354 width=65) (actual time=34.153..9237.774 rows=3333333 loops=3)
                     Buffers: shared hit=289 read=1631967
 Planning:
   Buffers: shared hit=55
 Planning Time: 0.267 ms
 JIT:
   Functions: 8
   Options: Inlining true, Optimization true, Expressions true, Deforming true
   Timing: Generation 0.530 ms (Deform 0.271 ms), Inlining 105.421 ms, Optimization 18.967 ms, Emission 21.549 ms, Total 146.467 ms
 Execution Time: 12441.202 ms
(22 rows)

```

### author_small — cold

```text
SET
                                                                        QUERY PLAN                                                                        
----------------------------------------------------------------------------------------------------------------------------------------------------------
 Limit  (cost=1688820.87..1688823.20 rows=20 width=65) (actual time=9914.342..9921.942 rows=20 loops=1)
   Buffers: shared hit=1703 read=1633031
   ->  Gather Merge  (cost=1688820.87..1693693.68 rows=41764 width=65) (actual time=9809.635..9817.233 rows=20 loops=1)
         Workers Planned: 2
         Workers Launched: 2
         Buffers: shared hit=1703 read=1633031
         ->  Sort  (cost=1687820.85..1687873.05 rows=20882 width=65) (actual time=9793.742..9793.745 rows=15 loops=3)
               Sort Key: articles.created_at DESC, articles.id DESC
               Sort Method: top-N heapsort  Memory: 29kB
               Buffers: shared hit=1703 read=1633031
               Worker 0:  Sort Method: top-N heapsort  Memory: 29kB
               Worker 1:  Sort Method: top-N heapsort  Memory: 29kB
               ->  Hash Join  (cost=2282.25..1687265.18 rows=20882 width=65) (actual time=120.674..9793.061 rows=152 loops=3)
                     Hash Cond: (articles.author_id = authors.id)
                     Buffers: shared hit=1615 read=1633031
                     ->  Parallel Seq Scan on articles  (cost=0.00..1674019.54 rows=4176354 width=73) (actual time=68.678..9551.588 rows=3333333 loops=3)
                           Buffers: shared hit=1 read=1632255
                     ->  Hash  (cost=2276.00..2276.00 rows=500 width=8) (actual time=25.494..25.495 rows=6 loops=3)
                           Buckets: 1024  Batches: 1  Memory Usage: 9kB
                           Buffers: shared hit=1552 read=776
                           ->  Seq Scan on authors  (cost=0.00..2276.00 rows=500 width=8) (actual time=10.458..25.467 rows=6 loops=3)
                                 Filter: (lower(name) = 'wawan permana'::text)
                                 Rows Removed by Filter: 99994
                                 Buffers: shared hit=1552 read=776
 Planning:
   Buffers: shared hit=118 read=17
 Planning Time: 2.777 ms
 JIT:
   Functions: 34
   Options: Inlining true, Optimization true, Expressions true, Deforming true
   Timing: Generation 1.560 ms (Deform 0.577 ms), Inlining 142.821 ms, Optimization 105.493 ms, Emission 61.573 ms, Total 311.447 ms
 Execution Time: 9940.734 ms
(32 rows)

```

### author_small — warm1

```text
SET
                                                                        QUERY PLAN                                                                        
----------------------------------------------------------------------------------------------------------------------------------------------------------
 Limit  (cost=1688820.87..1688823.20 rows=20 width=65) (actual time=9578.246..9585.344 rows=20 loops=1)
   Buffers: shared hit=2575 read=1632159
   ->  Gather Merge  (cost=1688820.87..1693693.68 rows=41764 width=65) (actual time=9491.967..9499.063 rows=20 loops=1)
         Workers Planned: 2
         Workers Launched: 2
         Buffers: shared hit=2575 read=1632159
         ->  Sort  (cost=1687820.85..1687873.05 rows=20882 width=65) (actual time=9477.436..9477.442 rows=16 loops=3)
               Sort Key: articles.created_at DESC, articles.id DESC
               Sort Method: top-N heapsort  Memory: 28kB
               Buffers: shared hit=2575 read=1632159
               Worker 0:  Sort Method: top-N heapsort  Memory: 28kB
               Worker 1:  Sort Method: top-N heapsort  Memory: 28kB
               ->  Hash Join  (cost=2282.25..1687265.18 rows=20882 width=65) (actual time=125.779..9476.747 rows=152 loops=3)
                     Hash Cond: (articles.author_id = authors.id)
                     Buffers: shared hit=2487 read=1632159
                     ->  Parallel Seq Scan on articles  (cost=0.00..1674019.54 rows=4176354 width=73) (actual time=71.886..9237.886 rows=3333333 loops=3)
                           Buffers: shared hit=97 read=1632159
                     ->  Hash  (cost=2276.00..2276.00 rows=500 width=8) (actual time=23.385..23.386 rows=6 loops=3)
                           Buckets: 1024  Batches: 1  Memory Usage: 9kB
                           Buffers: shared hit=2328
                           ->  Seq Scan on authors  (cost=0.00..2276.00 rows=500 width=8) (actual time=9.574..23.360 rows=6 loops=3)
                                 Filter: (lower(name) = 'wawan permana'::text)
                                 Rows Removed by Filter: 99994
                                 Buffers: shared hit=2328
 Planning:
   Buffers: shared hit=135
 Planning Time: 0.951 ms
 JIT:
   Functions: 34
   Options: Inlining true, Optimization true, Expressions true, Deforming true
   Timing: Generation 1.496 ms (Deform 0.531 ms), Inlining 139.683 ms, Optimization 97.967 ms, Emission 59.806 ms, Total 298.953 ms
 Execution Time: 9603.299 ms
(32 rows)

```

### author_small — warm2

```text
SET
                                                                        QUERY PLAN                                                                        
----------------------------------------------------------------------------------------------------------------------------------------------------------
 Limit  (cost=1688820.87..1688823.20 rows=20 width=65) (actual time=9816.872..9825.613 rows=20 loops=1)
   Buffers: shared hit=2671 read=1632063
   ->  Gather Merge  (cost=1688820.87..1693693.68 rows=41764 width=65) (actual time=9727.831..9736.568 rows=20 loops=1)
         Workers Planned: 2
         Workers Launched: 2
         Buffers: shared hit=2671 read=1632063
         ->  Sort  (cost=1687820.85..1687873.05 rows=20882 width=65) (actual time=9712.316..9712.320 rows=16 loops=3)
               Sort Key: articles.created_at DESC, articles.id DESC
               Sort Method: top-N heapsort  Memory: 29kB
               Buffers: shared hit=2671 read=1632063
               Worker 0:  Sort Method: top-N heapsort  Memory: 29kB
               Worker 1:  Sort Method: top-N heapsort  Memory: 28kB
               ->  Hash Join  (cost=2282.25..1687265.18 rows=20882 width=65) (actual time=141.014..9711.646 rows=152 loops=3)
                     Hash Cond: (articles.author_id = authors.id)
                     Buffers: shared hit=2583 read=1632063
                     ->  Parallel Seq Scan on articles  (cost=0.00..1674019.54 rows=4176354 width=73) (actual time=68.367..9467.506 rows=3333333 loops=3)
                           Buffers: shared hit=193 read=1632063
                     ->  Hash  (cost=2276.00..2276.00 rows=500 width=8) (actual time=23.678..23.679 rows=6 loops=3)
                           Buckets: 1024  Batches: 1  Memory Usage: 9kB
                           Buffers: shared hit=2328
                           ->  Seq Scan on authors  (cost=0.00..2276.00 rows=500 width=8) (actual time=9.646..23.655 rows=6 loops=3)
                                 Filter: (lower(name) = 'wawan permana'::text)
                                 Rows Removed by Filter: 99994
                                 Buffers: shared hit=2328
 Planning:
   Buffers: shared hit=135
 Planning Time: 0.716 ms
 JIT:
   Functions: 34
   Options: Inlining true, Optimization true, Expressions true, Deforming true
   Timing: Generation 1.725 ms (Deform 0.612 ms), Inlining 139.401 ms, Optimization 93.462 ms, Emission 56.647 ms, Total 291.236 ms
 Execution Time: 9843.522 ms
(32 rows)

```

### author_small — warm3

```text
SET
                                                                        QUERY PLAN                                                                        
----------------------------------------------------------------------------------------------------------------------------------------------------------
 Limit  (cost=1688820.87..1688823.20 rows=20 width=65) (actual time=9712.821..9721.538 rows=20 loops=1)
   Buffers: shared hit=2767 read=1631967
   ->  Gather Merge  (cost=1688820.87..1693693.68 rows=41764 width=65) (actual time=9627.279..9635.993 rows=20 loops=1)
         Workers Planned: 2
         Workers Launched: 2
         Buffers: shared hit=2767 read=1631967
         ->  Sort  (cost=1687820.85..1687873.05 rows=20882 width=65) (actual time=9612.161..9612.164 rows=17 loops=3)
               Sort Key: articles.created_at DESC, articles.id DESC
               Sort Method: top-N heapsort  Memory: 28kB
               Buffers: shared hit=2767 read=1631967
               Worker 0:  Sort Method: top-N heapsort  Memory: 28kB
               Worker 1:  Sort Method: top-N heapsort  Memory: 28kB
               ->  Hash Join  (cost=2282.25..1687265.18 rows=20882 width=65) (actual time=117.535..9611.418 rows=152 loops=3)
                     Hash Cond: (articles.author_id = authors.id)
                     Buffers: shared hit=2679 read=1631967
                     ->  Parallel Seq Scan on articles  (cost=0.00..1674019.54 rows=4176354 width=73) (actual time=67.717..9372.408 rows=3333333 loops=3)
                           Buffers: shared hit=289 read=1631967
                     ->  Hash  (cost=2276.00..2276.00 rows=500 width=8) (actual time=23.535..23.536 rows=6 loops=3)
                           Buckets: 1024  Batches: 1  Memory Usage: 9kB
                           Buffers: shared hit=2328
                           ->  Seq Scan on authors  (cost=0.00..2276.00 rows=500 width=8) (actual time=9.535..23.513 rows=6 loops=3)
                                 Filter: (lower(name) = 'wawan permana'::text)
                                 Rows Removed by Filter: 99994
                                 Buffers: shared hit=2328
 Planning:
   Buffers: shared hit=135
 Planning Time: 0.724 ms
 JIT:
   Functions: 34
   Options: Inlining true, Optimization true, Expressions true, Deforming true
   Timing: Generation 2.185 ms (Deform 0.715 ms), Inlining 137.038 ms, Optimization 90.878 ms, Emission 55.986 ms, Total 286.087 ms
 Execution Time: 9738.341 ms
(32 rows)

```

### author_syndication — cold

```text
SET
                                                                        QUERY PLAN                                                                        
----------------------------------------------------------------------------------------------------------------------------------------------------------
 Limit  (cost=1688820.87..1688823.20 rows=20 width=65) (actual time=9954.989..9972.577 rows=20 loops=1)
   Buffers: shared hit=1703 read=1633031
   ->  Gather Merge  (cost=1688820.87..1693693.68 rows=41764 width=65) (actual time=9867.481..9885.066 rows=20 loops=1)
         Workers Planned: 2
         Workers Launched: 2
         Buffers: shared hit=1703 read=1633031
         ->  Sort  (cost=1687820.85..1687873.05 rows=20882 width=65) (actual time=9850.607..9850.610 rows=16 loops=3)
               Sort Key: articles.created_at DESC, articles.id DESC
               Sort Method: top-N heapsort  Memory: 29kB
               Buffers: shared hit=1703 read=1633031
               Worker 0:  Sort Method: top-N heapsort  Memory: 28kB
               Worker 1:  Sort Method: top-N heapsort  Memory: 28kB
               ->  Hash Join  (cost=2282.25..1687265.18 rows=20882 width=65) (actual time=110.517..9681.320 rows=1000406 loops=3)
                     Hash Cond: (articles.author_id = authors.id)
                     Buffers: shared hit=1615 read=1633031
                     ->  Parallel Seq Scan on articles  (cost=0.00..1674019.54 rows=4176354 width=73) (actual time=77.161..9355.557 rows=3333333 loops=3)
                           Buffers: shared hit=1 read=1632255
                     ->  Hash  (cost=2276.00..2276.00 rows=500 width=8) (actual time=33.178..33.179 rows=1 loops=3)
                           Buckets: 1024  Batches: 1  Memory Usage: 9kB
                           Buffers: shared hit=1552 read=776
                           ->  Seq Scan on authors  (cost=0.00..2276.00 rows=500 width=8) (actual time=0.175..33.165 rows=1 loops=3)
                                 Filter: (lower(name) = 'syndication wire'::text)
                                 Rows Removed by Filter: 99999
                                 Buffers: shared hit=1552 read=776
 Planning:
   Buffers: shared hit=118 read=17
 Planning Time: 2.595 ms
 JIT:
   Functions: 34
   Options: Inlining true, Optimization true, Expressions true, Deforming true
   Timing: Generation 1.749 ms (Deform 0.625 ms), Inlining 160.458 ms, Optimization 97.087 ms, Emission 57.023 ms, Total 316.317 ms
 Execution Time: 9991.107 ms
(32 rows)

```

### author_syndication — warm1

```text
SET
                                                                        QUERY PLAN                                                                        
----------------------------------------------------------------------------------------------------------------------------------------------------------
 Limit  (cost=1688820.87..1688823.20 rows=20 width=65) (actual time=9834.017..9845.345 rows=20 loops=1)
   Buffers: shared hit=2576 read=1632158
   ->  Gather Merge  (cost=1688820.87..1693693.68 rows=41764 width=65) (actual time=9737.707..9749.033 rows=20 loops=1)
         Workers Planned: 2
         Workers Launched: 2
         Buffers: shared hit=2576 read=1632158
         ->  Sort  (cost=1687820.85..1687873.05 rows=20882 width=65) (actual time=9721.239..9721.243 rows=16 loops=3)
               Sort Key: articles.created_at DESC, articles.id DESC
               Sort Method: top-N heapsort  Memory: 28kB
               Buffers: shared hit=2576 read=1632158
               Worker 0:  Sort Method: top-N heapsort  Memory: 28kB
               Worker 1:  Sort Method: top-N heapsort  Memory: 28kB
               ->  Hash Join  (cost=2282.25..1687265.18 rows=20882 width=65) (actual time=95.929..9554.473 rows=1000406 loops=3)
                     Hash Cond: (articles.author_id = authors.id)
                     Buffers: shared hit=2488 read=1632158
                     ->  Parallel Seq Scan on articles  (cost=0.00..1674019.54 rows=4176354 width=73) (actual time=71.476..9243.497 rows=3333333 loops=3)
                           Buffers: shared hit=98 read=1632158
                     ->  Hash  (cost=2276.00..2276.00 rows=500 width=8) (actual time=24.274..24.275 rows=1 loops=3)
                           Buckets: 1024  Batches: 1  Memory Usage: 9kB
                           Buffers: shared hit=2328
                           ->  Seq Scan on authors  (cost=0.00..2276.00 rows=500 width=8) (actual time=0.039..24.262 rows=1 loops=3)
                                 Filter: (lower(name) = 'syndication wire'::text)
                                 Rows Removed by Filter: 99999
                                 Buffers: shared hit=2328
 Planning:
   Buffers: shared hit=135
 Planning Time: 0.719 ms
 JIT:
   Functions: 34
   Options: Inlining true, Optimization true, Expressions true, Deforming true
   Timing: Generation 1.692 ms (Deform 0.620 ms), Inlining 146.883 ms, Optimization 99.809 ms, Emission 59.434 ms, Total 307.818 ms
 Execution Time: 9868.079 ms
(32 rows)

```

### author_syndication — warm2

```text
SET
                                                                        QUERY PLAN                                                                        
----------------------------------------------------------------------------------------------------------------------------------------------------------
 Limit  (cost=1688820.87..1688823.20 rows=20 width=65) (actual time=9766.568..9776.412 rows=20 loops=1)
   Buffers: shared hit=2672 read=1632062
   ->  Gather Merge  (cost=1688820.87..1693693.68 rows=41764 width=65) (actual time=9680.771..9690.611 rows=20 loops=1)
         Workers Planned: 2
         Workers Launched: 2
         Buffers: shared hit=2672 read=1632062
         ->  Sort  (cost=1687820.85..1687873.05 rows=20882 width=65) (actual time=9664.903..9664.909 rows=15 loops=3)
               Sort Key: articles.created_at DESC, articles.id DESC
               Sort Method: top-N heapsort  Memory: 28kB
               Buffers: shared hit=2672 read=1632062
               Worker 0:  Sort Method: top-N heapsort  Memory: 28kB
               Worker 1:  Sort Method: top-N heapsort  Memory: 28kB
               ->  Hash Join  (cost=2282.25..1687265.18 rows=20882 width=65) (actual time=92.833..9495.760 rows=1000406 loops=3)
                     Hash Cond: (articles.author_id = authors.id)
                     Buffers: shared hit=2584 read=1632062
                     ->  Parallel Seq Scan on articles  (cost=0.00..1674019.54 rows=4176354 width=73) (actual time=69.489..9180.443 rows=3333333 loops=3)
                           Buffers: shared hit=194 read=1632062
                     ->  Hash  (cost=2276.00..2276.00 rows=500 width=8) (actual time=23.164..23.165 rows=1 loops=3)
                           Buckets: 1024  Batches: 1  Memory Usage: 9kB
                           Buffers: shared hit=2328
                           ->  Seq Scan on authors  (cost=0.00..2276.00 rows=500 width=8) (actual time=0.051..23.150 rows=1 loops=3)
                                 Filter: (lower(name) = 'syndication wire'::text)
                                 Rows Removed by Filter: 99999
                                 Buffers: shared hit=2328
 Planning:
   Buffers: shared hit=135
 Planning Time: 0.651 ms
 JIT:
   Functions: 34
   Options: Inlining true, Optimization true, Expressions true, Deforming true
   Timing: Generation 1.489 ms (Deform 0.525 ms), Inlining 142.770 ms, Optimization 93.525 ms, Emission 53.373 ms, Total 291.157 ms
 Execution Time: 9794.543 ms
(32 rows)

```

### author_syndication — warm3

```text
SET
                                                                        QUERY PLAN                                                                        
----------------------------------------------------------------------------------------------------------------------------------------------------------
 Limit  (cost=1688820.87..1688823.20 rows=20 width=65) (actual time=9845.766..9853.296 rows=20 loops=1)
   Buffers: shared hit=2768 read=1631966
   ->  Gather Merge  (cost=1688820.87..1693693.68 rows=41764 width=65) (actual time=9762.191..9769.718 rows=20 loops=1)
         Workers Planned: 2
         Workers Launched: 2
         Buffers: shared hit=2768 read=1631966
         ->  Sort  (cost=1687820.85..1687873.05 rows=20882 width=65) (actual time=9746.957..9746.961 rows=16 loops=3)
               Sort Key: articles.created_at DESC, articles.id DESC
               Sort Method: top-N heapsort  Memory: 28kB
               Buffers: shared hit=2768 read=1631966
               Worker 0:  Sort Method: top-N heapsort  Memory: 28kB
               Worker 1:  Sort Method: top-N heapsort  Memory: 28kB
               ->  Hash Join  (cost=2282.25..1687265.18 rows=20882 width=65) (actual time=98.938..9573.448 rows=1000406 loops=3)
                     Hash Cond: (articles.author_id = authors.id)
                     Buffers: shared hit=2680 read=1631966
                     ->  Parallel Seq Scan on articles  (cost=0.00..1674019.54 rows=4176354 width=73) (actual time=73.639..9249.763 rows=3333333 loops=3)
                           Buffers: shared hit=290 read=1631966
                     ->  Hash  (cost=2276.00..2276.00 rows=500 width=8) (actual time=25.077..25.078 rows=1 loops=3)
                           Buckets: 1024  Batches: 1  Memory Usage: 9kB
                           Buffers: shared hit=2328
                           ->  Seq Scan on authors  (cost=0.00..2276.00 rows=500 width=8) (actual time=0.051..25.066 rows=1 loops=3)
                                 Filter: (lower(name) = 'syndication wire'::text)
                                 Rows Removed by Filter: 99999
                                 Buffers: shared hit=2328
 Planning:
   Buffers: shared hit=135
 Planning Time: 0.679 ms
 JIT:
   Functions: 34
   Options: Inlining true, Optimization true, Expressions true, Deforming true
   Timing: Generation 1.539 ms (Deform 0.543 ms), Inlining 137.362 ms, Optimization 94.171 ms, Emission 68.115 ms, Total 301.186 ms
 Execution Time: 9870.229 ms
(32 rows)

```

### author_duplicate_name — cold

```text
SET
                                                                        QUERY PLAN                                                                        
----------------------------------------------------------------------------------------------------------------------------------------------------------
 Limit  (cost=1688820.87..1688823.20 rows=20 width=65) (actual time=9899.232..9917.399 rows=20 loops=1)
   Buffers: shared hit=1703 read=1633031
   ->  Gather Merge  (cost=1688820.87..1693693.68 rows=41764 width=65) (actual time=9815.348..9833.512 rows=20 loops=1)
         Workers Planned: 2
         Workers Launched: 2
         Buffers: shared hit=1703 read=1633031
         ->  Sort  (cost=1687820.85..1687873.05 rows=20882 width=65) (actual time=9798.700..9798.704 rows=15 loops=3)
               Sort Key: articles.created_at DESC, articles.id DESC
               Sort Method: top-N heapsort  Memory: 28kB
               Buffers: shared hit=1703 read=1633031
               Worker 0:  Sort Method: top-N heapsort  Memory: 29kB
               Worker 1:  Sort Method: top-N heapsort  Memory: 29kB
               ->  Hash Join  (cost=2282.25..1687265.18 rows=20882 width=65) (actual time=120.936..9797.362 rows=380 loops=3)
                     Hash Cond: (articles.author_id = authors.id)
                     Buffers: shared hit=1615 read=1633031
                     ->  Parallel Seq Scan on articles  (cost=0.00..1674019.54 rows=4176354 width=73) (actual time=73.286..9550.997 rows=3333333 loops=3)
                           Buffers: shared hit=1 read=1632255
                     ->  Hash  (cost=2276.00..2276.00 rows=500 width=8) (actual time=26.334..26.335 rows=16 loops=3)
                           Buckets: 1024  Batches: 1  Memory Usage: 9kB
                           Buffers: shared hit=1552 read=776
                           ->  Seq Scan on authors  (cost=0.00..2276.00 rows=500 width=8) (actual time=0.634..26.300 rows=16 loops=3)
                                 Filter: (lower(name) = 'john haryanto'::text)
                                 Rows Removed by Filter: 99984
                                 Buffers: shared hit=1552 read=776
 Planning:
   Buffers: shared hit=118 read=17
 Planning Time: 2.473 ms
 JIT:
   Functions: 34
   Options: Inlining true, Optimization true, Expressions true, Deforming true
   Timing: Generation 1.783 ms (Deform 0.735 ms), Inlining 138.330 ms, Optimization 98.119 ms, Emission 62.983 ms, Total 301.214 ms
 Execution Time: 9934.057 ms
(32 rows)

```

### author_duplicate_name — warm1

```text
SET
                                                                        QUERY PLAN                                                                        
----------------------------------------------------------------------------------------------------------------------------------------------------------
 Limit  (cost=1688820.87..1688823.20 rows=20 width=65) (actual time=9637.009..9644.732 rows=20 loops=1)
   Buffers: shared hit=2575 read=1632159
   ->  Gather Merge  (cost=1688820.87..1693693.68 rows=41764 width=65) (actual time=9540.159..9547.879 rows=20 loops=1)
         Workers Planned: 2
         Workers Launched: 2
         Buffers: shared hit=2575 read=1632159
         ->  Sort  (cost=1687820.85..1687873.05 rows=20882 width=65) (actual time=9524.235..9524.239 rows=15 loops=3)
               Sort Key: articles.created_at DESC, articles.id DESC
               Sort Method: top-N heapsort  Memory: 29kB
               Buffers: shared hit=2575 read=1632159
               Worker 0:  Sort Method: top-N heapsort  Memory: 28kB
               Worker 1:  Sort Method: top-N heapsort  Memory: 28kB
               ->  Hash Join  (cost=2282.25..1687265.18 rows=20882 width=65) (actual time=109.535..9522.977 rows=380 loops=3)
                     Hash Cond: (articles.author_id = authors.id)
                     Buffers: shared hit=2487 read=1632159
                     ->  Parallel Seq Scan on articles  (cost=0.00..1674019.54 rows=4176354 width=73) (actual time=68.501..9285.408 rows=3333333 loops=3)
                           Buffers: shared hit=97 read=1632159
                     ->  Hash  (cost=2276.00..2276.00 rows=500 width=8) (actual time=23.640..23.641 rows=16 loops=3)
                           Buckets: 1024  Batches: 1  Memory Usage: 9kB
                           Buffers: shared hit=2328
                           ->  Seq Scan on authors  (cost=0.00..2276.00 rows=500 width=8) (actual time=0.335..23.608 rows=16 loops=3)
                                 Filter: (lower(name) = 'john haryanto'::text)
                                 Rows Removed by Filter: 99984
                                 Buffers: shared hit=2328
 Planning:
   Buffers: shared hit=135
 Planning Time: 0.741 ms
 JIT:
   Functions: 34
   Options: Inlining true, Optimization true, Expressions true, Deforming true
   Timing: Generation 1.494 ms (Deform 0.534 ms), Inlining 144.709 ms, Optimization 94.000 ms, Emission 59.921 ms, Total 300.124 ms
 Execution Time: 9670.905 ms
(32 rows)

```

### author_duplicate_name — warm2

```text
SET
                                                                        QUERY PLAN                                                                        
----------------------------------------------------------------------------------------------------------------------------------------------------------
 Limit  (cost=1688820.87..1688823.20 rows=20 width=65) (actual time=9626.913..9639.851 rows=20 loops=1)
   Buffers: shared hit=2671 read=1632063
   ->  Gather Merge  (cost=1688820.87..1693693.68 rows=41764 width=65) (actual time=9536.969..9549.904 rows=20 loops=1)
         Workers Planned: 2
         Workers Launched: 2
         Buffers: shared hit=2671 read=1632063
         ->  Sort  (cost=1687820.85..1687873.05 rows=20882 width=65) (actual time=9521.602..9521.606 rows=16 loops=3)
               Sort Key: articles.created_at DESC, articles.id DESC
               Sort Method: top-N heapsort  Memory: 29kB
               Buffers: shared hit=2671 read=1632063
               Worker 0:  Sort Method: top-N heapsort  Memory: 28kB
               Worker 1:  Sort Method: top-N heapsort  Memory: 29kB
               ->  Hash Join  (cost=2282.25..1687265.18 rows=20882 width=65) (actual time=108.377..9520.297 rows=380 loops=3)
                     Hash Cond: (articles.author_id = authors.id)
                     Buffers: shared hit=2583 read=1632063
                     ->  Parallel Seq Scan on articles  (cost=0.00..1674019.54 rows=4176354 width=73) (actual time=68.799..9283.228 rows=3333333 loops=3)
                           Buffers: shared hit=193 read=1632063
                     ->  Hash  (cost=2276.00..2276.00 rows=500 width=8) (actual time=22.825..22.826 rows=16 loops=3)
                           Buckets: 1024  Batches: 1  Memory Usage: 9kB
                           Buffers: shared hit=2328
                           ->  Seq Scan on authors  (cost=0.00..2276.00 rows=500 width=8) (actual time=0.335..22.805 rows=16 loops=3)
                                 Filter: (lower(name) = 'john haryanto'::text)
                                 Rows Removed by Filter: 99984
                                 Buffers: shared hit=2328
 Planning:
   Buffers: shared hit=135
 Planning Time: 0.653 ms
 JIT:
   Functions: 34
   Options: Inlining true, Optimization true, Expressions true, Deforming true
   Timing: Generation 2.037 ms (Deform 0.769 ms), Inlining 138.764 ms, Optimization 96.172 ms, Emission 60.631 ms, Total 297.604 ms
 Execution Time: 9657.112 ms
(32 rows)

```

### author_duplicate_name — warm3

```text
SET
                                                                        QUERY PLAN                                                                        
----------------------------------------------------------------------------------------------------------------------------------------------------------
 Limit  (cost=1688820.87..1688823.20 rows=20 width=65) (actual time=9686.373..9693.978 rows=20 loops=1)
   Buffers: shared hit=2767 read=1631967
   ->  Gather Merge  (cost=1688820.87..1693693.68 rows=41764 width=65) (actual time=9599.655..9607.258 rows=20 loops=1)
         Workers Planned: 2
         Workers Launched: 2
         Buffers: shared hit=2767 read=1631967
         ->  Sort  (cost=1687820.85..1687873.05 rows=20882 width=65) (actual time=9584.281..9584.284 rows=16 loops=3)
               Sort Key: articles.created_at DESC, articles.id DESC
               Sort Method: top-N heapsort  Memory: 29kB
               Buffers: shared hit=2767 read=1631967
               Worker 0:  Sort Method: top-N heapsort  Memory: 28kB
               Worker 1:  Sort Method: top-N heapsort  Memory: 28kB
               ->  Hash Join  (cost=2282.25..1687265.18 rows=20882 width=65) (actual time=107.501..9582.917 rows=380 loops=3)
                     Hash Cond: (articles.author_id = authors.id)
                     Buffers: shared hit=2679 read=1631967
                     ->  Parallel Seq Scan on articles  (cost=0.00..1674019.54 rows=4176354 width=73) (actual time=67.031..9340.619 rows=3333333 loops=3)
                           Buffers: shared hit=289 read=1631967
                     ->  Hash  (cost=2276.00..2276.00 rows=500 width=8) (actual time=22.935..22.936 rows=16 loops=3)
                           Buckets: 1024  Batches: 1  Memory Usage: 9kB
                           Buffers: shared hit=2328
                           ->  Seq Scan on authors  (cost=0.00..2276.00 rows=500 width=8) (actual time=0.453..22.901 rows=16 loops=3)
                                 Filter: (lower(name) = 'john haryanto'::text)
                                 Rows Removed by Filter: 99984
                                 Buffers: shared hit=2328
 Planning:
   Buffers: shared hit=135
 Planning Time: 0.695 ms
 JIT:
   Functions: 34
   Options: Inlining true, Optimization true, Expressions true, Deforming true
   Timing: Generation 2.029 ms (Deform 0.678 ms), Inlining 136.049 ms, Optimization 90.457 ms, Emission 56.708 ms, Total 285.243 ms
 Execution Time: 9710.929 ms
(32 rows)

```
