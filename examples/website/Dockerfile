# Where the sites are made and checked. The packages are above /work, so that a site has none of its own.
#   docker build -t lcp-website . && docker run --rm --network none lcp-website
FROM node:24-slim@sha256:57701ab7c5e907b8a28c043c4ae5dad66156fc2016bc05602f07d688cf2c0202
RUN apt-get update && apt-get install -y --no-install-recommends git && rm -rf /var/lib/apt/lists/*
# The browser is outside the home folder, because a session isn't root in here.
ENV PLAYWRIGHT_BROWSERS_PATH=/browsers
WORKDIR /packages
RUN npm install --no-audit --no-fund astro@7.5.3 @astrojs/check@0.9.12 typescript@6 vitest@5.1.2 playwright@1.66.1 \
  && npx playwright install --with-deps --only-shell chromium && mv node_modules /
ENV PATH=/node_modules/.bin:$PATH ASTRO_TELEMETRY_DISABLED=1 CI=1
RUN git config --system --add safe.directory '*' && git config --system core.fileMode false
WORKDIR /work
COPY . /example
CMD ["sh", "/example/check.sh"]
