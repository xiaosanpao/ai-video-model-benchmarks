FROM alpine:3.21
WORKDIR /data
COPY README.md LICENSE ./
COPY benchmarks ./benchmarks
COPY prompts ./prompts
COPY docs ./docs
CMD ["sh", "-c", "ls -la /data /data/benchmarks && head -n 20 /data/benchmarks/2026-12-solar-brew-51-letter-benchmark.csv"]
