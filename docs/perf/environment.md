# Performance environment

- PostgreSQL: PostgreSQL 17.12 on x86_64-pc-linux-musl, compiled by gcc (Alpine 15.2.0) 15.2.0, 64-bit.
- PostgreSQL settings: `shared_buffers` = `128MB`, `work_mem` = `4MB`, `max_parallel_workers_per_gather` = `2`.
- OpenSearch: version `2.19.8`, configured heap `-Xms1g -Xmx1g` (1 GB), 1 node.
- Machine: RAM `7.5Gi` total (`free -h`), 8 CPUs (`nproc`); workspace disk `/dev/nvme1n1p2` on non-rotational NVMe storage.
- Container memory: Docker inspect `HostConfig.Memory` is `0` for both PostgreSQL and OpenSearch (no explicit Docker memory limit).

The dataset contains 10 million articles, uses seed 42, and has only the primary key.
