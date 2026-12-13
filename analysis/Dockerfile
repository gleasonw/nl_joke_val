# Runs the clip coverage report inside a Railway environment, where the
# service's DATABASE_URL and CLIENT_ID/CLIENT_SECRET are available. Build with
# the repository root as context. The report goes to the deploy logs.
FROM ghcr.io/astral-sh/uv:python3.12-bookworm-slim
WORKDIR /app
COPY analysis/clip_coverage.py .
RUN uv run --script clip_coverage.py --help > /dev/null
CMD ["sh", "-c", "uv run --script clip_coverage.py --days ${COVERAGE_DAYS:-400} --out /tmp/out; echo CLIP_COVERAGE_DONE; sleep infinity"]
